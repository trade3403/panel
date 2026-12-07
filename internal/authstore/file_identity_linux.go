package authstore

import (
	"os"
	"path/filepath"
	"syscall"
)

// FixtureFileIdentity is a point-in-time Linux filesystem check, not a
// race-free SQLite opener. The directory must be controlled by the service.
type FixtureFileIdentity struct {
	path string
	dir  os.FileInfo
	file os.FileInfo
	uid  uint32
}

func fixtureOwned(info os.FileInfo, uid uint32, directory bool) bool {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat.Uid != uid {
		return false
	}
	if directory {
		return info.IsDir() && info.Mode().Perm() == 0700 && info.Mode() == os.ModeDir|0700
	}
	return info.Mode().IsRegular() && info.Mode() == 0600 && stat.Nlink == 1
}

// InspectFixtureFile requires an existing database in a private directory.
// Ancestors and the SQLite VFS remain separate deployment trust boundaries.
func InspectFixtureFile(path string, uid uint32) (*FixtureFileIdentity, error) {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return nil, ErrUnavailable
	}
	dir, err := os.Lstat(filepath.Dir(path))
	if err != nil || !fixtureOwned(dir, uid, true) {
		return nil, ErrUnavailable
	}
	file, err := os.Lstat(path)
	if err != nil || !fixtureOwned(file, uid, false) {
		return nil, ErrUnavailable
	}
	identity := &FixtureFileIdentity{path: path, dir: dir, file: file, uid: uid}
	if err := identity.Recheck(); err != nil {
		return nil, err
	}
	return identity, nil
}

// Recheck detects observed directory/database replacement and unsafe
// existing sidecars. It cannot exclude races between observations.
func (i *FixtureFileIdentity) Recheck() error {
	if i == nil {
		return ErrUnavailable
	}
	dir, err := os.Lstat(filepath.Dir(i.path))
	if err != nil || !fixtureOwned(dir, i.uid, true) || !os.SameFile(i.dir, dir) {
		return ErrUnavailable
	}
	file, err := os.Lstat(i.path)
	if err != nil || !fixtureOwned(file, i.uid, false) || !os.SameFile(i.file, file) {
		return ErrUnavailable
	}
	for _, suffix := range []string{"-wal", "-shm", "-journal"} {
		sidecar, err := os.Lstat(i.path + suffix)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil || !fixtureOwned(sidecar, i.uid, false) {
			return ErrUnavailable
		}
	}
	return nil
}
