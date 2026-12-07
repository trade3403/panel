package authstore

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFixtureFileIdentity(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "authority.sqlite")
	uid := uint32(os.Geteuid())
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.Chmod(dir, 0700))
	must(os.WriteFile(path, []byte("fixture"), 0600))
	identity, err := InspectFixtureFile(path, uid)
	must(err)
	must(identity.Recheck())
	deny := func() {
		t.Helper()
		if identity.Recheck() != ErrUnavailable {
			t.Fatal("unsafe identity accepted")
		}
	}
	must(os.Chmod(path, 0644))
	deny()
	must(os.Chmod(path, 0600))
	must(os.Chmod(dir, 0755))
	deny()
	must(os.Chmod(dir, 0700))
	if _, err := InspectFixtureFile(path, uid^1); err != ErrUnavailable {
		t.Fatal("wrong owner accepted")
	}
	must(os.Link(path, path+".alias"))
	deny()
	must(os.Remove(path + ".alias"))
	must(os.Symlink(path, path+"-wal"))
	deny()
	must(os.Remove(path + "-wal"))
	must(os.WriteFile(path+"-shm", nil, 0644))
	deny()
	must(os.Chmod(path+"-shm", 0600))
	must(identity.Recheck())
	must(os.Rename(path, path+".old"))
	must(os.Symlink(path+".old", path))
	deny()
	must(os.Remove(path))
	must(os.WriteFile(path, []byte("replacement"), 0600))
	deny()
}
