package git

import (
	"os"\n\t"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

func TestResolveBranch(t *testing.T) {
	tests := []struct {
		name     string
		tag      string
		branches []string
		want     string
	}{
		{"empty tag", "", []string{"main"}, ""},
		{"exact", "main", []string{"main", "dev"}, "main"},
		{"branch slash to tag dash", "dev-v1", []string{"main", "dev/v1"}, "dev/v1"},
		{"tag dash to branch slash", "feature-login", []string{"feature/login"}, "feature/login"},
		{"fallback", "release", []string{"main", "dev"}, "release"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ResolveBranch(tt.tag, tt.branches); got != tt.want {
				t.Fatalf("ResolveBranch() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDirExists(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file")
	if err := os.WriteFile(file, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	if !DirExists(dir) {
		t.Fatal("DirExists() returned false for directory")
	}
	if DirExists(file) {
		t.Fatal("DirExists() returned true for regular file")
	}
	if DirExists(filepath.Join(dir, "missing")) {
		t.Fatal("DirExists() returned true for missing path")
	}
}

func TestListRemoteBranches(t *testing.T) {
	repo := initTestRepository(t)
	runGit(t, repo, "remote", "add", "origin", "https://example.invalid/repo.git")
	// Stub git output by creating the refs locally; branch -r reads remote-tracking refs.
	for _, ref := range []string{"main", "feature/login"} {
		runGit(t, repo, "update-ref", "refs/remotes/origin/"+ref, "HEAD")
	}
	branches, err := NewRunner(false, false).ListRemoteBranches(repo)
	if err != nil {
		t.Fatalf("ListRemoteBranches() error = %v", err)
	}
	want := []string{"feature/login", "main"}
	if !reflect.DeepEqual(branches, want) {
		t.Fatalf("ListRemoteBranches() = %#v, want %#v", branches, want)
	}
}

func initTestRepository(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	runGit(t, dir, "init", "-b", "main")
	runGit(t, dir, "config", "user.name", "Projector Tests")
	runGit(t, dir, "config", "user.email", "projector-tests@example.invalid")
	if err := os.WriteFile(filepath.Join(dir, "README"), []byte("test"), 0600); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "README")
	runGit(t, dir, "commit", "-m", "initial")
	return dir
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, output)
	}
}
