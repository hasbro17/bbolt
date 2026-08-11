//go:build linux

package bbolt

import (
	"fmt"
	"syscall"

	"golang.org/x/sys/unix"
)

// fadviseRandom advises the kernel that the database file is accessed randomly,
// using posix_fadvise(POSIX_FADV_RANDOM).
//
// This is deliberately used instead of madvise(MADV_RANDOM). Both disable
// readahead, but since Linux 6.4 (commit 8788f678) MADV_RANDOM also marks the
// mmap VMA VM_RAND_READ, which short-circuits the page cache's second-chance
// LRU and causes bbolt's hot pages to be evicted aggressively. That produces a
// large increase in major page faults and order-of-magnitude slower compaction.
// posix_fadvise zeroes the file's readahead window (f_ra.ra_pages) without
// setting VM_RAND_READ, so readahead stays suppressed while faulted-in pages age
// through the normal LRU. See etcd-io/bbolt#939.
func fadviseRandom(db *DB) error {
	err := unix.Fadvise(int(db.file.Fd()), 0, 0, unix.FADV_RANDOM)
	if err != nil && err != syscall.ENOSYS {
		// Ignore not implemented error in kernel because it still works.
		return fmt.Errorf("fadvise: %s", err)
	}
	return nil
}
