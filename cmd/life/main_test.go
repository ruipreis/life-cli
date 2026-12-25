package main

import (
	"github.com/ruipreis/life-cli/skills"
	"slices"
	"testing"
)

func TestSkillCoverage(t *testing.T) {
	for _, c := range newRoot().Commands() {
		if c.Name() != "skills" && c.Name() != "describe" && !slices.Contains(skills.Names(), c.Name()) {
			t.Errorf("missing skill for %s", c.Name())
		}
	}
}
