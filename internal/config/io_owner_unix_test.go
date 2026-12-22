//go:build !windows

package config

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeFileInfo struct {
	mode os.FileMode
	uid  uint32
}

func (f fakeFileInfo) Name() string       { return "fake" }
func (f fakeFileInfo) Size() int64        { return 0 }
func (f fakeFileInfo) Mode() os.FileMode  { return f.mode }
func (f fakeFileInfo) ModTime() time.Time { return time.Time{} }
func (f fakeFileInfo) IsDir() bool        { return f.mode.IsDir() }
func (f fakeFileInfo) Sys() interface{}   { return &syscall.Stat_t{Uid: f.uid} }

func TestUntrustedSymlink(t *testing.T) {
	me := uint32(os.Geteuid())
	other := me + 1000
	tests := []struct {
		name      string
		link, dir fakeFileInfo
		untrusted bool
	}{
		{"own link in own directory", fakeFileInfo{os.ModeSymlink, me}, fakeFileInfo{os.ModeDir | 0o755, me}, false},
		{"world-writable directory", fakeFileInfo{os.ModeSymlink, me}, fakeFileInfo{os.ModeDir | 0o777, me}, true},
		{"group-writable directory of another user", fakeFileInfo{os.ModeSymlink, other}, fakeFileInfo{os.ModeDir | 0o775, other}, true},
		{"group-writable own directory", fakeFileInfo{os.ModeSymlink, me}, fakeFileInfo{os.ModeDir | 0o775, me}, false},
		{"link of another user in another user's directory", fakeFileInfo{os.ModeSymlink, other}, fakeFileInfo{os.ModeDir | 0o755, other}, false},
		{"link of another user in own directory", fakeFileInfo{os.ModeSymlink, other}, fakeFileInfo{os.ModeDir | 0o755, me}, true},
		{"link of root", fakeFileInfo{os.ModeSymlink, 0}, fakeFileInfo{os.ModeDir | 0o755, me}, false},
		{"own link in sticky world-writable directory", fakeFileInfo{os.ModeSymlink, me}, fakeFileInfo{os.ModeDir | os.ModeSticky | 0o777, 0}, false},
		{"link of another user in sticky world-writable directory", fakeFileInfo{os.ModeSymlink, other}, fakeFileInfo{os.ModeDir | os.ModeSticky | 0o777, 0}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.untrusted, untrustedSymlink(tt.link, tt.dir))
		})
	}
}

func TestCanWriteInPlaceAfter(t *testing.T) {
	for _, errno := range []syscall.Errno{syscall.EACCES, syscall.EPERM, syscall.EBUSY, syscall.EXDEV} {
		assert.True(t, canWriteInPlaceAfter(&os.PathError{Op: "rename", Path: "x", Err: errno}), errno.Error())
	}
	for _, errno := range []syscall.Errno{syscall.ENOSPC, syscall.EDQUOT, syscall.EIO, syscall.EROFS} {
		assert.False(t, canWriteInPlaceAfter(&os.PathError{Op: "open", Path: "x", Err: errno}), errno.Error())
	}
}

func skipUnlessRoot(t *testing.T) {
	if !isRoot() {
		t.Skip("requires root")
	}
}

const nobodyUID = 65534

func TestWriteConfigKeepsOwnerOfExistingFileWhenRunAsRoot(t *testing.T) {
	skipUnlessRoot(t)
	file := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(file, []byte("contexts: []\n"), legacyFilePermission))
	require.NoError(t, os.Chown(file, nobodyUID, nobodyUID))

	require.NoError(t, WriteConfig(file, testConfig()))

	info, err := os.Stat(file)
	require.NoError(t, err)
	uid, _ := fileOwner(info)
	assert.Equal(t, nobodyUID, uid)
	assert.Equal(t, ConfigFilePermission, info.Mode().Perm())
}

func TestCreatesConfigAsRootForOtherUserWhenRunAsRoot(t *testing.T) {
	skipUnlessRoot(t)
	home := t.TempDir()
	require.NoError(t, os.Chown(home, nobodyUID, nobodyUID))
	file := filepath.Join(home, ".config", "stackstate-cli", "config.yaml")

	assert.True(t, CreatesConfigAsRootForOtherUser(file))
	require.NoError(t, os.MkdirAll(filepath.Dir(file), legacyDirPermission))
	require.NoError(t, os.WriteFile(file, []byte("contexts: []\n"), ConfigFilePermission))
	assert.False(t, CreatesConfigAsRootForOtherUser(file), "an existing file keeps its owner")
}

func TestWriteFileInPlaceRefusesSymlink(t *testing.T) {
	dir := t.TempDir()
	victim := filepath.Join(dir, "victim.txt")
	require.NoError(t, os.WriteFile(victim, []byte("keep me\n"), ConfigFilePermission))
	link := filepath.Join(dir, "config.yaml")
	require.NoError(t, os.Symlink(victim, link))

	err := writeFileInPlace(link, []byte("contexts: []\n"))

	require.Error(t, err)
	b, readErr := os.ReadFile(victim)
	require.NoError(t, readErr)
	assert.Equal(t, "keep me\n", string(b))
}
