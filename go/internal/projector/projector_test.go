package projector

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/withoutboat/nix-bin/projector/internal/config"
)

func TestRunClonesAndUpdatesRepositories(t *testing.T) {
	root := t.TempDir()
	remote := filepath.Join(root, "remote.git")
	seed := filepath.Join(root, "seed")
	home := filepath.Join(root, "home")

	runGit(t, root, "init", "--bare", "--initial-branch=main", remote)
	if err := os.MkdirAll(seed, 0755); err != nil {
		t.Fatal(err)
	}
	runGit(t, seed, "init", "-b", "main")
	runGit(t, seed, "config", "user.name", "Projector Tests")
	runGit(t, seed, "config", "user.email", "projector-tests@example.invalid")
	writeFile(t, filepath.Join(seed, "state.txt"), "first")
	runGit(t, seed, "add", "state.txt")
	runGit(t, seed, "commit", "-m", "first")
	runGit(t, seed, "remote", "add", "origin", remote)
	runGit(t, seed, "push", "-u", "origin", "main")

	cfg := &config.Config{Projects: []config.Project{{
		Name:  "nix",
		Repos: []config.RepoEntry{{Name: "nix-core", URL: remote}},
	}}}
	opts := Options{HomeDir: home, ContinueErrors: false}
	if err := New(opts, cfg).Run(); err != nil {
		t.Fatalf("first Run() error = %v", err)
	}

	clone := filepath.Join(home, "nix", "nix-core")
	assertFileContent(t, filepath.Join(clone, "state.txt"), "first")

	// Push another commit to the remote and ensure a second run pulls it.
	writeFile(t, filepath.Join(seed, "state.txt"), "second")
	runGit(t, seed, "add", "state.txt")
	runGit(t, seed, "commit", "-m", "second")
	runGit(t, seed, "push", "origin", "main")

	if err := New(opts, cfg).Run(); err != nil {
		t.Fatalf("second Run() error = %v", err)
	}
	assertFileContent(t, filepath.Join(clone, "state.txt"), "second")

	roots, err := os.ReadFile(filepath.Join(home, ".config", "projector", "roots"))
	if err != nil {
		t.Fatalf("reading roots file: %v", err)
	}
	if string(roots) != filepath.Join(home, "nix")+"\n" {
		t.Fatalf("roots file = %q", roots)
	}
}

func TestRunReturnsErrorWhenRepositorySyncFails(t *testing.T) {
	home := t.TempDir()
	cfg := &config.Config{Projects: []config.Project{{
		Name:  "nix",
		Repos: []config.RepoEntry{{Name: "missing", URL: filepath.Join(t.TempDir(), "does-not-exist.git")}},
	}}}
	err := New(Options{HomeDir: home, ContinueErrors: false}, cfg).Run()
	if err == nil {
		t.Fatal("Run() expected an error for an invalid remote")
	}
}

func writeFile(t *testing.T, path, value string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(value), 0600); err != nil {
		t.Fatal(err)
	}
}

func assertFileContent(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	if string(got) != want {
		t.Fatalf("%s = %q, want %q", path, got, want)
	}
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, output)
	}
}
