//go:build !windows

package config

import (
	"errors"
	"os"
	"syscall"
)

func fileOwner(info os.FileInfo) (uid int, ok bool) {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, false
	}
	return int(stat.Uid), true
}

func isRoot() bool { return os.Geteuid() == 0 }

const openNoFollow = syscall.O_NOFOLLOW

// ownedByCurrentUser reports whether the current user owns the file. Only the owner (or root) can change its mode.
func ownedByCurrentUser(info os.FileInfo) bool {
	uid, ok := fileOwner(info)
	return !ok || uid == os.Geteuid()
}

// untrustedSymlink reports whether another user could have planted or replaced the symlink, so following it could
// redirect a write to one of our files: the directory is writable by others (unless it is sticky, like /tmp, and
// the link is ours: then only we, the directory owner or root can replace it), or writable by a group while we do
// not own it, or the link is owned by someone other than us, the directory owner or root.
func untrustedSymlink(link, dir os.FileInfo) bool {
	dirOwner, okDir := fileOwner(dir)
	linkOwner, okLink := fileOwner(link)
	euid := os.Geteuid()
	perm := dir.Mode().Perm()
	if perm&0o002 != 0 {
		return dir.Mode()&os.ModeSticky == 0 || !okLink || linkOwner != euid
	}
	if !okDir || !okLink {
		return false
	}
	if perm&0o020 != 0 && dirOwner != euid {
		return true
	}
	return linkOwner != euid && linkOwner != dirOwner && linkOwner != 0
}

// canWriteInPlaceAfter reports whether an atomic write failed in a way where writing the file in place still works:
// the directory is not writable (EACCES/EPERM), the file is a bind mount (EBUSY), or rename crosses devices (EXDEV).
// Errors such as ENOSPC are excluded, as truncating the existing file could then lose it.
func canWriteInPlaceAfter(err error) bool {
	for _, errno := range []syscall.Errno{syscall.EACCES, syscall.EPERM, syscall.EBUSY, syscall.EXDEV} {
		if errors.Is(err, errno) {
			return true
		}
	}
	return false
}
