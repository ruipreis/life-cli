package skills_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/ruipreis/life-cli/internal/cli"
	"github.com/ruipreis/life-cli/skills"
)

func TestLifecycle(t *testing.T) {

	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	run := func(args ...string) string {
		t.Helper()
		root := cli.Root(skills.Command())
		root.SetArgs(append([]string{"skills"}, args...))
		var out bytes.Buffer
		root.SetOut(&out)
		if err := root.Execute(); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	run("install", "--all")
	run("install", "--all")
	for _, name := range skills.Names() {
		var shown struct{ Data string }
		if err := json.Unmarshal([]byte(run("show", name)), &shown); err != nil {
			t.Fatal(err)
		}
		if name != "life" {
			name = "life-" + name
		}
		for _, base := range []string{".agents", ".claude"} {
			file := filepath.Join(home, base, "skills", name, "SKILL.md")
			data, err := os.ReadFile(file)
			if err != nil || string(data) != shown.Data || !bytes.Contains(data, []byte("name: "+name+"\n")) {
				t.Fatal(file, err)
			}
		}
	}
	upgrade := filepath.Join(home, ".claude", "skills", "life", "SKILL.md")
	if err := os.WriteFile(upgrade, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(upgrade), ".life-sha256"), []byte(fmt.Sprintf("%x", sha256.Sum256([]byte("old")))), 0600); err != nil {
		t.Fatal(err)
	}
	run("install", "--claude")
	if data, err := os.ReadFile(upgrade); err != nil || !bytes.Contains(data, []byte("name: life")) {
		t.Fatal("failed upgrade")
	}
	local := filepath.Join(home, ".agents", "skills", "life", "SKILL.md")
	if err := os.WriteFile(local, []byte("custom"), 0600); err != nil {
		t.Fatal(err)
	}
	run("install", "--codex")
	run("uninstall", "--all")
	data, err := os.ReadFile(local)
	if err != nil || string(data) != "custom" {
		t.Fatal("overwrote edits")
	}
	if _, err = os.Stat(filepath.Join(home, ".claude", "skills", "life")); !os.IsNotExist(err) {
		t.Fatal("did not uninstall")
	}
}
