package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"sync"
	"unsafe"
)

// Interview explanation:
// - A fixed-size object memory pool preallocates aligned byte slabs divided into equal-sized slots.
// - Each free slot stores the intrusive next-free-slot index inside its raw bytes (free list).
// - Slot stride is max(objectSize, linkSize) rounded up to the required power-of-2 alignment.
// - Acquire pops a free slot under the pool mutex, releases the lock, and runs the constructor.
//   If construction fails or panics, the slot is returned to the free list.
// - Destroy runs the destructor/reset hook before returning the slot to the free list.
// - Complexity: O(1) Acquire and Destroy (excluding slab growth and caller constructor/destructor).
//
// Follow-up: Why avoid a naive lock-free atomic stack for the free list?
// - Reused nodes in a CAS stack suffer from ABA and memory-reclamation hazards.
// - Starting with a mutex is simple and safe; add per-worker/thread-local caches only after
//   measuring lock contention.

var (
	ErrPoolExhausted = errors.New("memory pool exhausted")
	ErrInvalidSlot   = errors.New("slot does not belong to this pool")
	ErrDoubleFree    = errors.New("slot already freed")
)

const (
	invalidIndex = ^uint64(0)
	linkSize     = 8 // 8 bytes to store uint64 next-free index inside unused slots
)

// SlotRef identifies an allocated slot inside a slab.
type SlotRef struct {
	slabIdx int
	slotIdx int
	data    []byte
}

type slab struct {
	raw        []byte
	baseOffset int
	allocated  []bool
}

// MemoryPool manages fixed-size aligned byte slots across one or more slabs.
type MemoryPool struct {
	mu           sync.Mutex
	objSize      int
	alignment    int
	stride       int
	slotsPerSlab int
	maxSlabs     int
	slabs        []*slab
	freeHead     uint64 // encodes (slabIdx << 32) | slotIdx, or invalidIndex
	freeCount    int
}

func isPowerOfTwo(n int) bool {
	return n > 0 && (n&(n-1)) == 0
}

func roundUp(size, align int) int {
	return (size + align - 1) &^ (align - 1)
}

func encodeIndex(slabIdx, slotIdx int) uint64 {
	return (uint64(uint32(slabIdx)) << 32) | uint64(uint32(slotIdx))
}

func decodeIndex(idx uint64) (int, int) {
	return int(uint32(idx >> 32)), int(uint32(idx))
}

// NewMemoryPool creates a fixed-size pool with one initial slab and an explicit maxSlabs budget.
func NewMemoryPool(objSize, alignment, slotsPerSlab, maxSlabs int) (*MemoryPool, error) {
	if objSize <= 0 {
		return nil, errors.New("object size must be positive")
	}
	if !isPowerOfTwo(alignment) || alignment < linkSize {
		if !isPowerOfTwo(alignment) {
			return nil, errors.New("alignment must be a power of two")
		}
		alignment = linkSize
	}
	if slotsPerSlab <= 0 || maxSlabs <= 0 {
		return nil, errors.New("slotsPerSlab and maxSlabs must be positive")
	}

	effSize := objSize
	if effSize < linkSize {
		effSize = linkSize
	}
	stride := roundUp(effSize, alignment)

	p := &MemoryPool{
		objSize:      objSize,
		alignment:    alignment,
		stride:       stride,
		slotsPerSlab: slotsPerSlab,
		maxSlabs:     maxSlabs,
		freeHead:     invalidIndex,
	}

	if err := p.addSlabLocked(); err != nil {
		return nil, err
	}
	return p, nil
}

func (p *MemoryPool) addSlabLocked() error {
	if len(p.slabs) >= p.maxSlabs {
		return ErrPoolExhausted
	}

	// Over-allocate by (alignment - 1) so the first slot is aligned to p.alignment.
	totalBytes := p.slotsPerSlab*p.stride + (p.alignment - 1)
	raw := make([]byte, totalBytes)
	baseAddr := uintptr(unsafe.Pointer(&raw[0]))
	rem := int(baseAddr % uintptr(p.alignment))
	baseOffset := 0
	if rem != 0 {
		baseOffset = p.alignment - rem
	}

	slabIdx := len(p.slabs)
	s := &slab{
		raw:        raw,
		baseOffset: baseOffset,
		allocated:  make([]bool, p.slotsPerSlab),
	}
	p.slabs = append(p.slabs, s)

	// Link all new slots into the intrusive free list (reverse order so slot 0 pops first).
	for i := p.slotsPerSlab - 1; i >= 0; i-- {
		slotBytes := p.slotSliceLocked(s, i)
		binary.LittleEndian.PutUint64(slotBytes[:linkSize], p.freeHead)
		p.freeHead = encodeIndex(slabIdx, i)
		p.freeCount++
	}
	return nil
}

func (p *MemoryPool) slotSliceLocked(s *slab, slotIdx int) []byte {
	start := s.baseOffset + slotIdx*p.stride
	return s.raw[start : start+p.objSize : start+p.stride]
}

func (p *MemoryPool) acquireSlot() (SlotRef, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.freeHead == invalidIndex {
		if err := p.addSlabLocked(); err != nil {
			return SlotRef{}, err
		}
	}

	slabIdx, slotIdx := decodeIndex(p.freeHead)
	s := p.slabs[slabIdx]
	slotBytes := p.slotSliceLocked(s, slotIdx)

	p.freeHead = binary.LittleEndian.Uint64(slotBytes[:linkSize])
	p.freeCount--
	s.allocated[slotIdx] = true

	// Zero raw storage before handing it to caller constructor.
	clear(slotBytes)

	return SlotRef{
		slabIdx: slabIdx,
		slotIdx: slotIdx,
		data:    slotBytes,
	}, nil
}

func (p *MemoryPool) returnSlot(ref SlotRef) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if ref.slabIdx < 0 || ref.slabIdx >= len(p.slabs) ||
		ref.slotIdx < 0 || ref.slotIdx >= p.slotsPerSlab {
		return ErrInvalidSlot
	}

	s := p.slabs[ref.slabIdx]
	if !s.allocated[ref.slotIdx] {
		return ErrDoubleFree
	}

	s.allocated[ref.slotIdx] = false
	slotBytes := p.slotSliceLocked(s, ref.slotIdx)
	clear(slotBytes)
	binary.LittleEndian.PutUint64(slotBytes[:linkSize], p.freeHead)
	p.freeHead = encodeIndex(ref.slabIdx, ref.slotIdx)
	p.freeCount++
	return nil
}

// Create acquires a free slot under the mutex, releases the lock, and runs construct.
// If construct returns an error or panics, the slot is returned to the free list.
func (p *MemoryPool) Create(construct func(slot []byte) error) (ref SlotRef, err error) {
	ref, err = p.acquireSlot()
	if err != nil {
		return SlotRef{}, err
	}

	defer func() {
		if r := recover(); r != nil {
			_ = p.returnSlot(ref)
			panic(r)
		}
	}()

	if construct != nil {
		if err = construct(ref.data); err != nil {
			_ = p.returnSlot(ref)
			return SlotRef{}, err
		}
	}
	return ref, nil
}

// Destroy runs the optional destructor outside the pool lock and returns the slot.
func (p *MemoryPool) Destroy(ref SlotRef, destroy func(slot []byte)) error {
	// Validate ownership before invoking destructor to avoid corrupting unallocated slots.
	p.mu.Lock()
	if ref.slabIdx < 0 || ref.slabIdx >= len(p.slabs) ||
		ref.slotIdx < 0 || ref.slotIdx >= p.slotsPerSlab {
		p.mu.Unlock()
		return ErrInvalidSlot
	}
	if !p.slabs[ref.slabIdx].allocated[ref.slotIdx] {
		p.mu.Unlock()
		return ErrDoubleFree
	}
	p.mu.Unlock()

	if destroy != nil {
		destroy(ref.data)
	}
	return p.returnSlot(ref)
}

// Stats returns (slabCount, freeSlots, totalCapacity, strideBytes).
func (p *MemoryPool) Stats() (int, int, int, int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.slabs), p.freeCount, len(p.slabs) * p.slotsPerSlab, p.stride
}

type PacketDescriptor struct {
	Seq     uint64
	Length  uint32
	Payload [52]byte // 64 bytes total
}

func main() {
	const descriptorSize = int(unsafe.Sizeof(PacketDescriptor{}))
	pool, err := NewMemoryPool(descriptorSize, 64, 1024, 2)
	if err != nil {
		panic(err)
	}

	slabs, freeSlots, totalCap, stride := pool.Stats()
	fmt.Printf("Initialized pool: slabs=%d free=%d/%d stride=%d bytes\n", slabs, freeSlots, totalCap, stride)

	var allocated []SlotRef
	for i := 0; i < 1024; i++ {
		seq := uint64(i + 1)
		ref, err := pool.Create(func(slot []byte) error {
			pkt := (*PacketDescriptor)(unsafe.Pointer(&slot[0]))
			pkt.Seq = seq
			pkt.Length = 128
			return nil
		})
		if err != nil {
			panic(err)
		}
		allocated = append(allocated, ref)
	}

	_, freeAfterAlloc, _, _ := pool.Stats()
	fmt.Printf("After 1024 allocations: free=%d\n", freeAfterAlloc)

	for _, ref := range allocated {
		err := pool.Destroy(ref, func(slot []byte) {
			pkt := (*PacketDescriptor)(unsafe.Pointer(&slot[0]))
			pkt.Seq = 0
			pkt.Length = 0
		})
		if err != nil {
			panic(err)
		}
	}

	_, freeAfterDestroy, _, _ := pool.Stats()
	fmt.Printf("After 1024 destroys: free=%d\n", freeAfterDestroy)
}
