# Go Internals & Concurrency — Interview Questions

A structured collection of Go concurrency, synchronization, and low-level system design (LLD) interview problems, organized strictly in **Easy → Medium → Hard** order.

> **Excel Tracker:** [Go_Concurrency_Interview_Questions.xlsx](./Go_Concurrency_Interview_Questions.xlsx)

---

## Progress Summary

| Difficulty | Total | Done | Not Started | Progress | Folder Range |
| :--- | :---: | :---: | :---: | :---: | :--- |
| **Easy** | 11 | 11 | 0 | 100.0% | `1E` – `11E` |
| **Medium** | 19 | 19 | 0 | 100.0% | `12M` – `30M` |
| **Hard** | 12 | 12 | 0 | 100.0% | `31H` – `42H` |
| **Total** | **42** | **42** | **0** | **100.0%** | `1E` – `42H` |

---

## Easy (`1E` – `11E`)

| Folder ID | Orig ID | Question | Source / Topic | Status | Folder |
| :--- | :--- | :--- | :--- | :---: | :--- |
| `1E` | `E1` | Print in Order | LeetCode 1114 | ✅ Done | [1E - Print in Order (LeetCode 1114)](./1E%20-%20Print%20in%20Order%20%28LeetCode%201114%29/) |
| `2E` | `E2` | Print FooBar Alternately | LeetCode 1115 | ✅ Done | [2E - Print FooBar Alternately (LeetCode 1115)](./2E%20-%20Print%20FooBar%20Alternately%20%28LeetCode%201115%29/) |
| `3E` | `E3` | Print Zero Even Odd | LeetCode 1116 | ✅ Done | [3E - Print Zero Even Odd (LeetCode 1116)](./3E%20-%20Print%20Zero%20Even%20Odd%20%28LeetCode%201116%29/) |
| `4E` | `E4` | Parallel sum of a slice with WaitGroup | Custom (Go) | ✅ Done | [4E - Parallel Sum of Slice](./4E%20-%20Parallel%20Sum%20of%20Slice/) |
| `5E` | `E5` | Concurrency-safe counter: mutex vs atomic, run under `-race` | Custom (Go) | ✅ Done | [5E - Mutex vs Atomic Counter](./5E%20-%20Mutex%20vs%20Atomic%20Counter/) |
| `6E` | `E6` | Ping-pong between two goroutines | Custom (Go) | ✅ Done | [6E - Ping Pong Goroutines](./6E%20-%20Ping%20Pong%20Goroutines/) |
| `7E` | `E7` | Generator / pipeline of squares | Custom (Go) | ✅ Done | [7E - Square Pipeline](./7E%20-%20Square%20Pipeline/) |
| `8E` | `E8` | Timeout with `select` + `context.WithTimeout` | Custom (Go) | ✅ Done | [8E - Timeout with Context](./8E%20-%20Timeout%20with%20Context/) |
| `9E` | `E9` | Fan-in merge of N channels | Custom (Go) | ✅ Done | [9E - Fan-In Merge](./9E%20-%20Fan-In%20Merge/) |
| `10E` | `E10` | Worker pool returning results in input order | Custom (Go) | ✅ Done | [10E - Ordered Worker Pool](./10E%20-%20Ordered%20Worker%20Pool/) |
| `11E` | `Bonus` | Fan-out channel distribution pattern | Custom (Go) | ✅ Done | [11E - Fan-Out Pattern](./11E%20-%20Fan-Out%20Pattern/) |

---

## Medium (`12M` – `30M`)

| Folder ID | Orig ID | Question | Source / Topic | Status | Folder |
| :--- | :--- | :--- | :--- | :---: | :--- |
| `12M` | `M1` | Building H2O | LeetCode 1117 | ✅ Done | [12M - Building H2O (LeetCode 1117)](./12M%20-%20Building%20H2O%20%28LeetCode%201117%29/) |
| `13M` | `M2` | Fizz Buzz Multithreaded | LeetCode 1195 | ✅ Done | [13M - Fizz Buzz Multithreaded (LeetCode 1195)](./13M%20-%20Fizz%20Buzz%20Multithreaded%20%28LeetCode%201195%29/) |
| `14M` | `M3 / LLD #3` | Bounded blocking queue — once with `sync.Cond`, once with channels | LeetCode 1188 (Premium) / Producer-consumer, backpressure | ✅ Done | [14M - Bounded Blocking Queue (LeetCode 1188)](./14M%20-%20Bounded%20Blocking%20Queue%20%28LeetCode%201188%29/) |
| `15M` | `M4 / H9 / LLD #13` | Token-bucket, multi-policy & per-key sliding-window TTL rate limiter | Custom (Go) / Extensibility, concurrency | ✅ Done | [15M - Rate Limiter (Token Bucket, Multi-Policy & Sliding Window TTL)](./15M%20-%20Rate%20Limiter%20%28Token%20Bucket%2C%20Multi-Policy%20%26%20Sliding%20Window%20TTL%29/) |
| `16M` | `M5` | Fetch N URLs in parallel, cancel all on first error (`errgroup`-style) | Custom (Go) | ✅ Done | [16M - Fail-Fast Concurrent URL Fetcher](./16M%20-%20Fail-Fast%20Concurrent%20URL%20Fetcher/) |
| `17M` | `M6 / LLD #1` | Concurrent LRU cache with `RWMutex` (plus LFU & KV store) | Custom (Go) / Caching, locking | ✅ Done | [17M - Concurrent Cache (LRU, LFU & KV Store)](./17M%20-%20Concurrent%20Cache%20%28LRU%2C%20LFU%20%26%20KV%20Store%29/) |
| `18M` | `M7` | Pub/sub broker with unsubscribe and no goroutine leaks | Custom (Go) | ✅ Done | [18M - PubSub Broker](./18M%20-%20PubSub%20Broker/) |
| `19M` | `M8` | Bounded-parallelism pipeline using a semaphore | Custom (Go) | ✅ Done | [19M - Bounded-Parallelism URL Fetcher](./19M%20-%20Bounded-Parallelism%20URL%20Fetcher/) |
| `20M` | `M9` | Implement your own `singleflight` | Custom (Go) | ✅ Done | [20M - SingleFlight](./20M%20-%20SingleFlight/) |
| `21M` | `M10` | Web Crawler Multithreaded | LeetCode 1242 (Premium) | ✅ Done | [21M - Web Crawler Multithreaded (LeetCode 1242)](./21M%20-%20Web%20Crawler%20Multithreaded%20%28LeetCode%201242%29/) |
| `22M` | `LLD #2` | Design a hashmap without STL | Hashing, memory management | ✅ Done | [22M - Hashmap Without STL](./22M%20-%20Hashmap%20Without%20STL/) |
| `23M` | `LLD #4` | Design a thread pool | Task execution, shutdown | ✅ Done | [23M - Thread Pool](./23M%20-%20Thread%20Pool/) |
| `24M` | `LLD #5` | Design a priority-based task scheduler | Fairness, starvation | ✅ Done | [24M - Priority-Based Task Scheduler](./24M%20-%20Priority-Based%20Task%20Scheduler/) |
| `25M` | `LLD #9` | Design a concurrent circular buffer | Synchronization, buffer ownership | ✅ Done | [25M - Concurrent Circular Buffer](./25M%20-%20Concurrent%20Circular%20Buffer/) |
| `26M` | `LLD #10` | Design an asynchronous logging library | Buffering, batching, overload | ✅ Done | [26M - Asynchronous Logging Library](./26M%20-%20Asynchronous%20Logging%20Library/) |
| `27M` | `LLD #15` | Design an internal metrics collection system | Ingestion, aggregation, storage | ✅ Done | [27M - Internal Metrics Collection System](./27M%20-%20Internal%20Metrics%20Collection%20System/) |
| `28M` | `Bonus` | IP Event Deduplication (Go Map + Ticker) | Custom (Go) / Channel `select`, TTL map eviction | ✅ Done | [28M - IP Event Deduplication (Go Map + Ticker)](./28M%20-%20IP%20Event%20Deduplication%20%28Go%20Map%20%2B%20Ticker%29/) |
| `29M` | `LLD #7` | Design a memory pool for fixed-size objects | Allocation performance | ✅ Done | [29M - Memory Pool for Fixed-Size Objects](./29M%20-%20Memory%20Pool%20for%20Fixed-Size%20Objects/) |
| `30M` | `LLD #12` | Design a connection pool | Resource limits, timeouts | ✅ Done | [30M - Connection Pool](./30M%20-%20Connection%20Pool/) |

---

## Hard (`31H` – `42H`)

| Folder ID | Orig ID | Question | Source / Topic | Status | Folder |
| :--- | :--- | :--- | :--- | :---: | :--- |
| `31H` | `H1` | Dining Philosophers, deadlock-free | LeetCode 1226 | ✅ Done | [31H - Dining Philosophers (LeetCode 1226)](./31H%20-%20Dining%20Philosophers%20%28LeetCode%201226%29/) |
| `32H` | `H2` | Delay queue / timer scheduler with cancellation | Custom (Go) | ✅ Done | [32H - Delay Scheduler](./32H%20-%20Delay%20Scheduler/) |
| `33H` | `H3` | WaitGroup and semaphore built from atomics and channels | Custom (Go) | ✅ Done | [33H - WaitGroup and Semaphore from Atomics and Channels](./33H%20-%20WaitGroup%20and%20Semaphore%20from%20Atomics%20and%20Channels/) |
| `34H` | `H4` | Sharded concurrent map | Custom (Go) | ✅ Done | [34H - Sharded Concurrent Map](./34H%20-%20Sharded%20Concurrent%20Map/) |
| `35H` | `H5` | Circuit breaker (`closed` / `open` / `half-open`) safe under concurrency | Custom (Go) | ✅ Done | [35H - Circuit Breaker](./35H%20-%20Circuit%20Breaker/) |
| `36H` | `H6` | Graceful shutdown: drain HTTP server + worker pool within a deadline | Custom (Go) | ✅ Done | [36H - Graceful Shutdown](./36H%20-%20Graceful%20Shutdown/) |
| `37H` | `H7 / LLD #8` | Writer-preferring RW lock built from primitives | Custom (Go) / Synchronization, fairness | ✅ Done | [37H - Writer-Preferring RW Lock](./37H%20-%20Writer-Preferring%20RW%20Lock/) |
| `38H` | `H8` | Mini `client-go`-style workqueue: dedupe, rate-limited retries, in-flight tracking | Custom (Go) | ✅ Done | [38H - Workqueue (Dedupe, Rate-Limited Retries & In-Flight)](./38H%20-%20Workqueue%20%28Dedupe%2C%20Rate-Limited%20Retries%20%26%20In-Flight%29/) |
| `39H` | `H10` | Parallel merge sort with bounded goroutines, benchmarked vs sequential | Custom (Go) | ✅ Done | [39H - Parallel Merge Sort](./39H%20-%20Parallel%20Merge%20Sort/) |
| `40H` | `LLD #6` | Design a memory allocator supporting `malloc` and `free` | Fragmentation, allocation | ✅ Done | [40H - Memory Allocator (malloc & free)](./40H%20-%20Memory%20Allocator%20%28malloc%20%26%20free%29/) |
| `41H` | `LLD #11` | Design a timer service for millions of scheduled tasks | Timing wheels, cancellation | ✅ Done | [41H - Timer Service for Millions of Tasks](./41H%20-%20Timer%20Service%20for%20Millions%20of%20Tasks/) |
| `42H` | `Bonus` | Kafka-style topic / partition / consumer-group PubSub broker | Custom (Go) | ✅ Done | [42H - Kafka-Style PubSub Broker](./42H%20-%20Kafka-Style%20PubSub%20Broker/) |

---

## Low-Level System Design (LLD) Reference

| LLD # | Question | Core Focus | Difficulty | Status | Mapped Folder |
| :---: | :--- | :--- | :---: | :---: | :--- |
| 1 | Design a thread-safe LRU cache | Caching, locking | Medium | ✅ Done | [17M - Concurrent Cache (LRU, LFU & KV Store)](./17M%20-%20Concurrent%20Cache%20%28LRU%2C%20LFU%20%26%20KV%20Store%29/LRU/) |
| 2 | Design a hashmap without STL | Hashing, memory management | Medium | ✅ Done | [22M - Hashmap Without STL](./22M%20-%20Hashmap%20Without%20STL/) |
| 3 | Design a bounded blocking queue | Producer-consumer, backpressure | Medium | ✅ Done | [14M - Bounded Blocking Queue (LeetCode 1188)](./14M%20-%20Bounded%20Blocking%20Queue%20%28LeetCode%201188%29/) |
| 4 | Design a thread pool | Task execution, shutdown | Medium | ✅ Done | [23M - Thread Pool](./23M%20-%20Thread%20Pool/) |
| 5 | Design a priority-based task scheduler | Fairness, starvation | Medium | ✅ Done | [24M - Priority-Based Task Scheduler](./24M%20-%20Priority-Based%20Task%20Scheduler/) |
| 6 | Design a memory allocator supporting `malloc` and `free` | Fragmentation, allocation | Hard | ✅ Done | [40H - Memory Allocator (malloc & free)](./40H%20-%20Memory%20Allocator%20%28malloc%20%26%20free%29/) |
| 7 | Design a memory pool for fixed-size objects | Allocation performance | Medium | ✅ Done | [29M - Memory Pool for Fixed-Size Objects](./29M%20-%20Memory%20Pool%20for%20Fixed-Size%20Objects/) |
| 8 | Design a reader-writer lock | Synchronization, fairness | Hard | ✅ Done | [37H - Writer-Preferring RW Lock](./37H%20-%20Writer-Preferring%20RW%20Lock/) |
| 9 | Design a concurrent circular buffer | Synchronization, buffer ownership | Medium | ✅ Done | [25M - Concurrent Circular Buffer](./25M%20-%20Concurrent%20Circular%20Buffer/) |
| 10 | Design an asynchronous logging library | Buffering, batching, overload | Medium | ✅ Done | [26M - Asynchronous Logging Library](./26M%20-%20Asynchronous%20Logging%20Library/) |
| 11 | Design a timer service for millions of scheduled tasks | Timing wheels, cancellation | Hard | ✅ Done | [41H - Timer Service for Millions of Tasks](./41H%20-%20Timer%20Service%20for%20Millions%20of%20Tasks/) |
| 12 | Design a connection pool | Resource limits, timeouts | Medium | ✅ Done | [30M - Connection Pool](./30M%20-%20Connection%20Pool/) |
| 13 | Design a rate limiter supporting multiple policies | Extensibility, concurrency | Medium | ✅ Done | [15M - Rate Limiter (Token Bucket, Multi-Policy & Sliding Window TTL)](./15M%20-%20Rate%20Limiter%20%28Token%20Bucket%2C%20Multi-Policy%20%26%20Sliding%20Window%20TTL%29/) |
| 15 | Design an internal metrics collection system | Ingestion, aggregation, storage | Medium | ✅ Done | [27M - Internal Metrics Collection System](./27M%20-%20Internal%20Metrics%20Collection%20System/) |
