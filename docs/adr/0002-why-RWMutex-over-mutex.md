• With sync.Mutex: Even though reading from a Go map is completely safe as long as nobody is writing to it, Mutex treats every GET like a write. Goroutines queue up single-file, turning your concurrent web server into a sequential bottleneck.

• With sync.RWMutex: All 10,000 GET requests call mu.RLock() and read from the map at the exact same time across all available CPU cores. Only when one of the 5 POST requests calls mu.Lock() does the store pause new readers, wait for active readers to finish, apply the write, and resume concurrent reads.
