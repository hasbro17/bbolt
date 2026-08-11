//go:build !linux

package bbolt

// fadviseRandom is a no-op on platforms without posix_fadvise (e.g. Darwin).
//
// The MADV_RANDOM page-eviction regression that posix_fadvise(POSIX_FADV_RANDOM)
// works around only exists on Linux 6.4+, so other platforms simply use the
// kernel's default access-pattern behavior. See etcd-io/bbolt#939.
func fadviseRandom(db *DB) error {
	return nil
}
