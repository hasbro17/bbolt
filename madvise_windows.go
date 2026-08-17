package bbolt

// madvise is a no-op on Windows, which has no mmap access-pattern hint. Unlike
// the mlock stubs this does not panic: SetMmapAdvice is a best-effort hint and
// callers (e.g. etcd) link this on Windows.
func madvise(_ *DB, _ bool) error { return nil }
