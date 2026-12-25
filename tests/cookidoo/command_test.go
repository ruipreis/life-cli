package cookidoo_test

import (
	"bytes"
	"encoding/json"
	"github.com/ruipreis/life-cli/integrations/cookidoo"
	"github.com/ruipreis/life-cli/internal/cli"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDiscovery(t *testing.T) {
	c := cli.Root(cookidoo.Command())
	var buf bytes.Buffer
	c.SetOut(&buf)
	c.SetArgs([]string{"describe", "--json"})
	if err := c.Execute(); err != nil {
		t.Fatal(err)
	}
	var result struct {
		Version int
		Data    []struct{ Usage, Effect string }
	}
	if err := json.Unmarshal(buf.Bytes(), &result); err != nil || result.Version != 1 || len(result.Data) != 7 {
		t.Fatal(buf.String())
	}
	for _, entry := range result.Data {
		if entry.Effect == "" || entry.Usage == "" {
			t.Fatal(entry)
		}
	}
}

func run(args ...string) ([]byte, error) {
	c := cli.Root(cookidoo.Command())
	var buf bytes.Buffer
	c.SetOut(&buf)
	c.SetArgs(append([]string{"cookidoo"}, args...))
	err := c.Execute()
	return buf.Bytes(), err
}

func TestPlan(t *testing.T) {
	today := time.Now().AddDate(0, 0, 1)
	path := filepath.Join(t.TempDir(), "plan.json")
	check := func(data []byte) error {
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
		_, err := run("validate", path)
		return err
	}
	type Meal struct{ Date, ID, Name string }
	rows := []Meal{}
	for i := 0; i < 7; i++ {
		rows = append(rows, Meal{today.AddDate(0, 0, i).Format(time.DateOnly), "r" + string(rune('1'+i)), "Test"})
		data, _ := json.Marshal(map[string]any{"meals": rows})
		err := check(data)
		if (err == nil) != (i == 4 || i == 6) {
			t.Fatal(i, err)
		}
	}
	for _, bad := range []Meal{{today.AddDate(0, 0, 6).Format(time.DateOnly), "r1", "Duplicate"}, {today.AddDate(0, 0, 8).Format(time.DateOnly), "r9", "Gap"}, {today.AddDate(0, 0, 6).Format(time.DateOnly), "r9", " "}} {
		rows[6] = bad
		data, _ := json.Marshal(map[string]any{"meals": rows})
		if err := check(data); err == nil {
			t.Fatal(bad)
		}
	}
}
