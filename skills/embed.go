// Package skills bundles agent instructions with the executable.
package skills

import (
	"crypto/sha256"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/ruipreis/life-cli/internal/cli"
	"github.com/spf13/cobra"
)

//go:embed */SKILL.md
var files embed.FS

func Names() []string {
	paths, _ := fs.Glob(files, "*/SKILL.md")
	for i, path := range paths {
		paths[i] = strings.TrimSuffix(path, "/SKILL.md")
	}
	return paths
}

func installedName(name string) string {
	if name == "life" {
		return name
	}
	return "life-" + name
}

func Command() *cobra.Command {
	group := &cobra.Command{Use: "skills", Short: "Inspect or install embedded agent skills"}
	add := func(use, desc, effect string, args cobra.PositionalArgs) *cobra.Command {
		cmd := &cobra.Command{Use: use, Short: desc, Args: args, RunE: run, Annotations: map[string]string{"effect": effect}}
		group.AddCommand(cmd)
		return cmd
	}
	add("list", "List bundled skill names", "read", cobra.NoArgs)
	add("show NAME", "Read a bundled skill as Markdown", "read", cobra.ExactArgs(1))
	for _, verb := range []string{"install", "uninstall"} {
		c := add(verb, "Manage bundled skills for the selected agents", "local-write", cobra.NoArgs)
		c.Flags().Bool("codex", false, "Codex (~/.agents/skills)")
		c.Flags().Bool("claude", false, "Claude Code (~/.claude/skills)")
		c.Flags().Bool("all", false, "Both agents")
	}
	return group
}

func run(cmd *cobra.Command, args []string) error {
	switch cmd.Name() {
	case "list":
		return cli.Result(cmd, Names())
	case "show":
		for _, name := range Names() {
			if args[0] == name || args[0] == installedName(name) {
				data, err := files.ReadFile(name + "/SKILL.md")
				if err != nil {
					return err
				}
				return cli.Result(cmd, string(data))
			}
		}
		return errors.New("unknown skill. Use life skills list")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	all, _ := cmd.Flags().GetBool("all")
	results := map[string]string{}
	for _, agent := range []string{"codex", "claude"} {
		enabled, _ := cmd.Flags().GetBool(agent)
		if !enabled && !all {
			continue
		}
		base := ".agents"
		if agent == "claude" {
			base = ".claude"
		}
		for _, name := range Names() {
			data, err := files.ReadFile(name + "/SKILL.md")
			if err != nil {
				return err
			}
			dir := filepath.Join(home, base, "skills", installedName(name))
			status, err := manage(dir, data, cmd.Name() == "install")
			if err != nil {
				return err
			}
			results[dir] = status
		}
	}
	if len(results) == 0 {
		return errors.New("select --codex, --claude or --all")
	}
	return cli.Result(cmd, results)
}

func digest(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

// Only update files whose contents still match our last installation.
func manage(dir string, data []byte, install bool) (string, error) {
	file := filepath.Join(dir, "SKILL.md")
	marker := filepath.Join(dir, ".life-sha256")
	info, err := os.Lstat(dir)
	if errors.Is(err, fs.ErrNotExist) {
		if !install {
			return "absent", nil
		}
		if err = os.MkdirAll(filepath.Dir(dir), 0755); err != nil {
			return "", err
		}
		if err = os.Mkdir(dir, 0755); err != nil {
			return "", err
		}
	} else {
		if err != nil {
			return "", err
		}
		if !info.IsDir() {
			return "skipped-unmanaged", nil
		}
		for _, path := range []string{file, marker} {
			stat, e := os.Lstat(path)
			if e != nil || !stat.Mode().IsRegular() {
				return "skipped-unmanaged", nil
			}
		}
		old, e := os.ReadFile(file)
		if e != nil {
			return "", e
		}
		hash, e := os.ReadFile(marker)
		if e != nil {
			return "", e
		}
		if digest(old) != string(hash) {
			return "skipped-modified", nil
		}
		if !install {
			for _, path := range []string{file, marker} {
				if err = os.Remove(path); err != nil {
					return "", err
				}
			}
			if children, e := os.ReadDir(dir); e == nil && len(children) == 0 {
				err = os.Remove(dir)
			}
			return "removed", err
		}
		if digest(data) == string(hash) {
			return "unchanged", nil
		}
	}
	if err = replace(file, data); err != nil {
		return "", err
	}
	return "installed", replace(marker, []byte(digest(data)))
}

func replace(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".life-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}
