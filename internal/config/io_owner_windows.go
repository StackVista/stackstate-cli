//go:build windows

package config

import (
	"errors"
	"io/fs"
	"os"
	"syscall"
)

// POSIX ownership and permission bits are not meaningful on Windows; access is controlled by ACLs.
func fileOwner(os.FileInfo) (uid int, ok bool) { return 0, false }

func isRoot() bool { return false }

// Windows has no O_NOFOLLOW; reparse points are handled by the ACL of the target.
const openNoFollow = 0

func ownedByCurrentUser(os.FileInfo) bool { return true }

func untrustedSymlink(os.FileInfo, os.FileInfo) bool { return false }

const (
	errorSharingViolation syscall.Errno = 32
	errorLockViolation    syscall.Errno = 33
)

// canWriteInPlaceAfter reports whether an atomic write failed because the file or directory is locked or not
// writable (e.g. opened by an editor or a virus scanner), in which case writing in place may still work.
func canWriteInPlaceAfter(err error) bool {
	return errors.Is(err, fs.ErrPermission) || errors.Is(err, errorSharingViolation) || errors.Is(err, errorLockViolation)
}
