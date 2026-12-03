// Package mergesort implements merge sort with bounded spawned goroutines.
package mergesort

import "sync"

const parallelThreshold = 2048

func Sequential(input []int) []int {
	a := append([]int(nil), input...)
	var sort func([]int)
	sort = func(x []int) {
		if len(x) <= 1 {
			return
		}
		m := len(x) / 2
		sort(x[:m])
		sort(x[m:])
		mergeInto(x, x[:m], x[m:])
	}
	sort(a)
	return a
}
func mergeInto(dst, left, right []int) {
	tmp := make([]int, 0, len(dst))
	i, j := 0, 0
	for i < len(left) && j < len(right) {
		if left[i] <= right[j] {
			tmp = append(tmp, left[i])
			i++
		} else {
			tmp = append(tmp, right[j])
			j++
		}
	}
	tmp = append(tmp, left[i:]...)
	tmp = append(tmp, right[j:]...)
	copy(dst, tmp)
}

// Parallel sorts input using at most maxGoroutines total sorting goroutines,
// including the caller. Small partitions are sorted sequentially.
func Parallel(input []int, maxGoroutines int) []int {
	if maxGoroutines < 1 {
		panic("maxGoroutines must be positive")
	}
	a := append([]int(nil), input...)
	sem := make(chan struct{}, maxGoroutines-1)
	var sort func([]int)
	sort = func(x []int) {
		if len(x) <= 1 {
			return
		}
		m := len(x) / 2
		left, right := x[:m], x[m:]
		if len(x) < parallelThreshold {
			sort(left)
			sort(right)
			mergeInto(x, left, right)
			return
		}
		select {
		case sem <- struct{}{}:
			var wg sync.WaitGroup
			wg.Add(1)
			go func() { defer wg.Done(); defer func() { <-sem }(); sort(left) }()
			sort(right)
			wg.Wait()
		default:
			sort(left)
			sort(right)
		}
		mergeInto(x, left, right)
	}
	sort(a)
	return a
}
