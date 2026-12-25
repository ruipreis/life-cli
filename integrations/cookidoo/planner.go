package cookidoo

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

var word = regexp.MustCompile(`\pL+`)

func words(name string) []string { return word.FindAllString(strings.ToLower(name), -1) }

func (c *client) draft(today, start time.Time, days, n int, themes, names []string) (any, error) {
	l, err := c.library(today, days)
	if err != nil {
		return nil, err
	}
	blocked, seen := map[string]bool{}, map[string]bool{}
	saved, related := []recipe{}, []recipe{}
	seeds := []string{}
	seed := func(r recipe) {
		if len(seeds) >= 3 || !recipeID.MatchString(r.ID) {
			return
		}
		longest := ""
		for _, w := range words(r.Name) {
			if utf8.RuneCountInString(w) > utf8.RuneCountInString(longest) {
				longest = w
			}
		}
		if longest == "" {
			longest = r.Name
		}
		for _, s := range seeds {
			if s == longest {
				return
			}
		}
		seeds = append(seeds, longest)
	}
	for i := 0; i < days; i++ {
		for _, r := range l.Recent[today.AddDate(0, 0, -i).Format(time.DateOnly)] {
			blocked[r.ID] = true
			seed(r)
		}
	}
	selected := map[string]bool{}
	for _, name := range names {
		selected[strings.ToLower(name)] = false
	}
	for _, coll := range l.Collections {
		key := strings.ToLower(coll.Name)
		if _, ok := selected[key]; len(selected) > 0 && !ok {
			continue
		}
		if len(selected) > 0 {
			selected[key] = true
		}
		for _, r := range coll.Recipes {
			if !seen[r.ID] && recipeID.MatchString(r.ID) {
				seen[r.ID] = true
				r.Source = coll.Name
				saved = append(saved, r)
				seed(r)
			}
		}
	}
	for k, found := range selected {
		if !found {
			return nil, fmt.Errorf("unknown collection %q", k)
		}
	}
	if len(themes) == 0 {
		themes = seeds
	}
	for _, q := range themes {
		hits, err := c.search(q)
		if err != nil {
			return nil, err
		}
		for _, r := range hits {
			if seen[r.ID] || !recipeID.MatchString(r.ID) {
				continue
			}
			seen[r.ID] = true
			r.Source = "search: " + q
			related = append(related, r)
		}
	}
	meals, err := selectMeals(start, n, saved, related, blocked)
	if err != nil {
		return nil, err
	}
	return map[string]any{"version": 1, "meals": meals, "recent": l.Recent, "searches": themes}, nil
}

func selectMeals(start time.Time, n int, saved, related []recipe, blocked map[string]bool) ([]recipe, error) {
	used, sources := map[string]bool{}, map[string]bool{}
	meals := []recipe{}
	for i := range n {
		pools := [][]recipe{saved, related}
		if i == 2 || i == 5 {
			pools[0], pools[1] = related, saved
		}
		var choice recipe
		best := 0
		for _, pool := range pools {
			for _, r := range pool {
				if blocked[r.ID] {
					continue
				}
				score := 0
				counted := map[string]bool{}
				for _, w := range words(r.Name) {
					if used[w] && !counted[w] {
						score++
						counted[w] = true
					}
				}
				if choice.ID == "" || sources[choice.Source] && !sources[r.Source] || sources[choice.Source] == sources[r.Source] && score < best {
					choice, best = r, score
				}
			}
			if choice.ID != "" {
				break
			}
		}
		if choice.ID == "" {
			return nil, errors.New("too few dinners. Add --theme terms or shorten --days")
		}
		blocked[choice.ID] = true
		sources[choice.Source] = true
		for _, w := range words(choice.Name) {
			used[w] = true
		}
		choice.Date = start.AddDate(0, 0, i).Format(time.DateOnly)
		meals = append(meals, choice)
	}
	return meals, nil
}
