package cookidoo

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/ruipreis/life-cli/internal/cli"
	"github.com/spf13/cobra"
	"os"
	"regexp"
	"strings"
	"time"
)

type Meal struct{ Date, ID, Name string }

var recipeID = regexp.MustCompile("^r[0-9]+$")

func checkPlan(data []byte, today time.Time) (int, error) {
	var plan struct {
		Meals   []Meal
		Version *int
	}
	if err := json.Unmarshal(data, &plan); err != nil {
		return 0, err
	}
	if plan.Version != nil && *plan.Version != 1 {
		return 0, errors.New("unsupported plan version")
	}
	n := len(plan.Meals)
	if n != 5 && n != 7 {
		return 0, errors.New("expected five or seven dinners")
	}
	seen := map[string]bool{}
	var start time.Time
	for i, m := range plan.Meals {
		day, err := time.Parse(time.DateOnly, m.Date)
		if i == 0 {
			start = day
		}
		if err != nil || m.Date < today.Format(time.DateOnly) || !day.Equal(start.AddDate(0, 0, i)) {
			return 0, fmt.Errorf("meal %d: dates must be consecutive and start today or later", i+1)
		}
		if !recipeID.MatchString(m.ID) || seen[m.ID] || strings.TrimSpace(m.Name) == "" {
			return 0, fmt.Errorf("meal %d: expected unique recipe ID and name", i+1)
		}
		seen[m.ID] = true
	}
	return n, nil
}
func validate(c *cobra.Command, args []string) error {
	data, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}
	n, err := checkPlan(data, time.Now())
	if err != nil {
		return err
	}
	return cli.Result(c, map[string]any{"valid": true, "length": n})
}

func loadPlan(file string, today time.Time) ([]Meal, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	if _, err = checkPlan(data, today); err != nil {
		return nil, err
	}
	var p struct{ Meals []Meal }
	err = json.Unmarshal(data, &p)
	return p.Meals, err
}

func save(path string, v any) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err = enc.Encode(v); err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	return closeErr
}
