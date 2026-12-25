package cookidoo

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Simulate a partially scheduled plan. A failed calendar write must prevent deletion.
func TestPublish(t *testing.T) {
	for _, scenario := range []string{"success", "missing-day", "stale", "list-changed", "occupied"} {
		t.Run(scenario, func(t *testing.T) {
			start := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
			rows := []Meal{}
			for i := range 5 {
				rows = append(rows, Meal{start.AddDate(0, 0, i).Format(time.DateOnly), fmt.Sprintf("r%d", i), "Dinner"})
			}
			days := map[string]string{rows[0].Date: "r0"}
			if scenario == "occupied" {
				days[rows[0].Date] = "r9"
			}
			puts, reads := 0, 0
			cleared, filled := false, false
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				enc := json.NewEncoder(w)
				switch {
				case r.Method == "GET" && strings.Contains(r.URL.Path, "/my-week/"):
					list := []any{}
					for d, id := range days {
						list = append(list, map[string]any{"dayKey": d, "recipes": []entry{{id, "Dinner"}}})
					}
					enc.Encode(map[string]any{"myDays": list})
				case r.Method == "GET" && strings.HasPrefix(r.URL.Path, "/recipes/recipe/"):
					enc.Encode(entry{filepath.Base(r.URL.Path), "Dinner"})
				case r.Method == "GET" && r.URL.Path == "/shopping/pt-PT":
					reads++
					recipes, extras := []any{}, []any{}
					if scenario == "list-changed" && reads >= 3 {
						extras = append(extras, map[string]string{"id": "x", "name": "Milk"})
					}
					if filled {
						for _, m := range rows {
							recipes = append(recipes, map[string]any{"id": m.ID, "recipeIngredientGroups": []any{map[string]string{"ingredientNotation": "Rice"}}})
						}
					}
					enc.Encode(map[string]any{"recipes": recipes, "additionalItems": extras, "customerRecipes": []any{}})
				case r.Method == "PUT" && r.URL.Path == "/planning/pt-PT/api/my-day":
					puts++
					var body struct {
						DayKey    string
						RecipeIds []string
					}
					if json.NewDecoder(r.Body).Decode(&body) != nil || len(body.RecipeIds) != 1 {
						t.Error("bad calendar payload")
						return
					}
					if scenario != "missing-day" {
						days[body.DayKey] = body.RecipeIds[0]
					}
				case r.Method == "DELETE" && r.URL.Path == "/shopping/pt-PT":
					cleared = true
				case r.Method == "POST" && r.URL.Path == "/shopping/pt-PT/recipes/add":
					var body map[string][]string
					if !cleared || json.NewDecoder(r.Body).Decode(&body) != nil || len(body["recipeIDs"]) != 5 {
						t.Error("invalid refill")
					}
					filled = true
				default:
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
					w.WriteHeader(404)
				}
			}))
			defer server.Close()
			c := client{ctx: context.Background(), base: server.URL, http: server.Client(), lang: "pt-PT"}
			path := filepath.Join(t.TempDir(), "plan.json")
			result, err := c.publish(rows, path, "")
			if puts != 0 || cleared {
				t.Fatal("preview mutated account")
			}
			if scenario == "occupied" {
				if err == nil {
					t.Fatal("expected conflict")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			token := result.(preview).Token
			if scenario == "stale" {
				token = "invalid"
			}
			_, err = c.publish(rows, path, token)
			if scenario == "success" {
				if err != nil || puts != 4 || !filled {
					t.Fatalf("writes=%d filled=%v err=%v", puts, filled, err)
				}
				if _, err = os.Stat(filepath.Join(filepath.Dir(path), "shopping-"+token+".json")); err != nil {
					t.Fatal(err)
				}
			} else if err == nil || cleared || scenario == "stale" && puts != 0 {
				t.Fatal("failed to protect existing state")
			}
		})
	}
}
