//go:build !windows

package bbolt

import (
	"fmt"
	"syscall"

	"golang.org/x/sys/unix"
)

// madvise re-issues the mmap access-pattern hint over the live mapping.
// random==true applies MADV_RANDOM, random==false applies MADV_NORMAL. It is a
// no-op when the file is not currently mapped (closed, or between munmap and
// remap). The caller must hold db.mmaplock.
func madvise(db *DB, random bool) error {
	if db.dataref == nil {
		return nil
	}
	advice := syscall.MADV_RANDOM
	if !random {
		advice = syscall.MADV_NORMAL
	}
	if err := unix.Madvise(db.dataref[:db.datasz], advice); err != nil && err != syscall.ENOSYS {
		return fmt.Errorf("madvise: %s", err)
	}
	return nil
}
