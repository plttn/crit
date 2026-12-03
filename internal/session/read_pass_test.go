package session

import (
	"path/filepath"
	"testing"

	"github.com/tomasz-tomczyk/crit/internal/vcs"
)

// passCountingVCS records the read passes a session opens (vcs.ReadPasser).
type passCountingVCS struct {
	*vcs.GitVCS
	roots []string
	open  int
}

func (v *passCountingVCS) BeginReadPass(root string) func() {
	v.roots = append(v.roots, root)
	v.open++
	return func() { v.open-- }
}

// Session start reads the working tree inside one read pass on the repo
// root, and closes it before returning.
func TestNewGitSession_ReadsInOneReadPass(t *testing.T) {
	dir := initTestRepo(t)
	setHome(t, t.TempDir())
	writeFile(t, filepath.Join(dir, "a.go"), "package sample\n")
	gitT(t, dir, "add", "-A")
	gitT(t, dir, "commit", "-m", "base")
	gitT(t, dir, "checkout", "-b", "feature")
	writeFile(t, filepath.Join(dir, "a.go"), "package sample\n\nfunc a() {}\n")
	chdirForTest(t, dir)

	v := &passCountingVCS{GitVCS: &vcs.GitVCS{}}
	sess, err := NewGitSession(v, nil)
	if err != nil {
		t.Fatal(err)
	}
	quiesceSession(t, sess)

	if len(v.roots) != 1 || v.roots[0] != sess.RepoRoot {
		t.Errorf("read passes opened on %v, want one on %s", v.roots, sess.RepoRoot)
	}
	if v.open != 0 {
		t.Errorf("%d read passes still open after session start", v.open)
	}
}
