package cookidoo

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"time"
)

type cart struct {
	Recipes     []recipe `json:"recipes"`
	Ingredients []item   `json:"ingredients"`
	Extras      []item   `json:"extras"`
}
type item struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Owned       bool   `json:"is_owned"`
	Description string `json:"description,omitempty"`
	Preparation string `json:"preparation,omitempty"`
}
type quantity struct{ Value, From, To any }

func (q quantity) String() string {
	if q.Value != nil {
		return fmt.Sprint(q.Value)
	}
	if q.From != nil || q.To != nil {
		return fmt.Sprint(q.From, " - ", q.To)
	}
	return ""
}
func (c *client) shopping() (cart, error) {
	type rawItem struct {
		ID, Name, IngredientNotation, UnitNotation, Preparation string
		IsOwned                                                 bool
		Quantity                                                quantity
	}
	type rawRecipe struct {
		ID, Title              string
		RecipeIngredientGroups []rawItem
	}
	var data struct {
		Recipes, CustomerRecipes []rawRecipe
		AdditionalItems          []rawItem
	}
	result := cart{[]recipe{}, []item{}, []item{}}
	err := c.request("GET", "/shopping/"+c.lang, "", nil, &data)
	if err != nil {
		return result, err
	}
	if data.Recipes == nil || data.CustomerRecipes == nil || data.AdditionalItems == nil {
		return result, errors.New("incomplete shopping list")
	}
	for _, r := range append(data.Recipes, data.CustomerRecipes...) {
		result.Recipes = append(result.Recipes, recipe{ID: r.ID, Name: r.Title})
		for _, i := range r.RecipeIngredientGroups {
			result.Ingredients = append(result.Ingredients, item{i.ID, i.IngredientNotation, i.IsOwned, strings.TrimSpace(i.Quantity.String() + " " + i.UnitNotation), i.Preparation})
		}
	}
	for _, i := range data.AdditionalItems {
		result.Extras = append(result.Extras, item{ID: i.ID, Name: i.Name, Owned: i.IsOwned})
	}
	sort.Slice(result.Recipes, func(i, j int) bool { return result.Recipes[i].ID < result.Recipes[j].ID })
	for _, items := range [][]item{result.Ingredients, result.Extras} {
		sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
	}
	return result, nil
}

type dinner struct {
	recipe
	Servings string `json:"servings"`
	Seconds  int    `json:"seconds"`
}
type preview struct {
	Dinners []dinner `json:"dinners"`
	Add     []string `json:"add_dates"`
	Before  cart     `json:"delete_entire_list"`
	Token   string   `json:"token"`
}

func (c *client) review(rows []Meal, start time.Time) (preview, error) {
	p := preview{Add: []string{}}
	existing, err := c.calendar(start, len(rows))
	if err != nil {
		return p, err
	}
	for _, r := range rows {
		entries := existing[r.Date]
		if len(entries) == 0 {
			p.Add = append(p.Add, r.Date)
		} else if len(entries) != 1 || entries[0].ID != r.ID {
			return p, fmt.Errorf("calendar conflict on %s", r.Date)
		}
		var detail struct {
			ID, Title   string
			ServingSize struct{ Quantity quantity }
			Times       []struct {
				Type     string
				Quantity struct{ Value int }
			}
		}
		path := c.recipePath(r.ID)
		if err = c.request("GET", path, "", nil, &detail); err != nil {
			return p, err
		}
		if detail.ID != r.ID || detail.Title != r.Name {
			return p, fmt.Errorf("recipe name or ID mismatch for %s", r.ID)
		}
		d := dinner{recipe: recipe{ID: r.ID, Name: r.Name, Date: r.Date, URL: c.base + path}, Servings: detail.ServingSize.Quantity.String()}
		for _, v := range detail.Times {
			if v.Type == "totalTime" {
				d.Seconds = v.Quantity.Value
			}
		}
		p.Dinners = append(p.Dinners, d)
	}
	p.Before, err = c.shopping()
	if err != nil {
		return p, err
	}
	data, err := json.Marshal([]any{c.email, c.country, c.lang, p})
	if err != nil {
		return p, err
	}
	p.Token = fmt.Sprintf("%x", sha256.Sum256(data))[:16]
	return p, nil
}
func (c *client) publish(rows []Meal, file, token string) (any, error) {
	start, err := time.Parse(time.DateOnly, rows[0].Date)
	if err != nil {
		return nil, err
	}
	p, err := c.review(rows, start)
	if err != nil {
		return nil, err
	}
	if token == "" {
		return p, nil
	}
	if token != p.Token {
		return nil, errors.New("preview changed or invalid token. Review again before confirming")
	}
	backup := filepath.Join(filepath.Dir(file), "shopping-"+token+".json")
	if err = save(backup, p.Before); err != nil {
		return nil, err
	}
	count, err := c.apply(p, start)
	if err != nil {
		return nil, fmt.Errorf("%w. Inspect calendar and shopping list before retrying. Backup: %s", err, backup)
	}
	return map[string]any{"published": p.Dinners, "backup": backup, "ingredient_count": count}, nil
}

func (c *client) apply(p preview, start time.Time) (int, error) {
	added := map[string]bool{}
	for _, day := range p.Add {
		added[day] = true
	}
	ids := []string{}
	for _, d := range p.Dinners {
		ids = append(ids, d.ID)
		if !added[d.Date] {
			continue
		}
		payload := map[string]any{"dayKey": d.Date, "recipeIds": []string{d.ID}}
		if err := c.request("PUT", "/planning/"+c.lang+"/api/my-day", "", payload, nil); err != nil {
			return 0, err
		}
	}
	days, err := c.calendar(start, len(ids))
	if err != nil {
		return 0, err
	}
	for _, d := range p.Dinners {
		if entries := days[d.Date]; len(entries) != 1 || entries[0].ID != d.ID {
			return 0, errors.New("calendar verification failed")
		}
	}
	current, err := c.shopping()
	if err != nil {
		return 0, err
	}
	if !reflect.DeepEqual(current, p.Before) {
		return 0, errors.New("shopping list changed")
	}
	path := "/shopping/" + c.lang
	if err = c.request("DELETE", path, "", nil, nil); err != nil {
		return 0, err
	}
	if err = c.request("POST", path+"/recipes/add", "", map[string]any{"recipeIDs": ids}, nil); err != nil {
		return 0, err
	}
	after, err := c.shopping()
	if err != nil {
		return 0, err
	}
	sort.Strings(ids)
	if len(after.Recipes) != len(ids) || len(after.Ingredients) == 0 || len(after.Extras) > 0 {
		return 0, errors.New("shopping list verification failed")
	}
	for i, r := range after.Recipes {
		if r.ID != ids[i] {
			return 0, errors.New("unexpected shopping recipe")
		}
	}
	return len(after.Ingredients), nil
}
