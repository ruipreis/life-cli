package cookidoo

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

type recipe struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	URL    string `json:"url,omitempty"`
	Source string `json:"source,omitempty"`
	Date   string `json:"date,omitempty"`
}
type entry struct{ ID, Title string }

func (e entry) brief() recipe { return recipe{ID: e.ID, Name: e.Title} }

type schedule map[string][]recipe
type collection struct {
	Name    string   `json:"name"`
	Source  string   `json:"source"`
	Recipes []recipe `json:"recipes"`
}
type library struct {
	Collections []collection `json:"collections"`
	Recent      schedule     `json:"recent"`
}

func (c *client) recipePath(id string) string { return "/recipes/recipe/" + c.lang + "/" + id }
func (c *client) search(query string) ([]recipe, error) {
	lang := strings.Split(c.lang, "-")[0]
	var hits struct{ Data []entry }
	path := "/search/" + lang + "?pageSize=20&languages=" + lang + "&query=" + url.QueryEscape(query)
	if err := c.request("GET", path, "", nil, &hits); err != nil {
		return nil, err
	}
	results := []recipe{}
	for _, e := range hits.Data {
		r := e.brief()
		r.URL = c.base + c.recipePath(r.ID)
		results = append(results, r)
	}
	return results, nil
}

func (c *client) calendar(start time.Time, n int) (schedule, error) {
	result := schedule{}
	for i := 0; i < n; i += 7 {
		day := start.AddDate(0, 0, i).Format(time.DateOnly)
		var week struct {
			MyDays []struct {
				DayKey            string
				Recipes           []entry
				CustomerRecipeIds []string
				TotalRecipeCount  int
			}
		}
		if err := c.request("GET", "/planning/"+c.lang+"/api/my-week/"+day, "", nil, &week); err != nil {
			return nil, err
		}
		if week.MyDays == nil {
			return nil, errors.New("missing calendar data")
		}
		for _, d := range week.MyDays {
			if _, err := time.Parse(time.DateOnly, d.DayKey); err != nil {
				return nil, err
			}
			if d.DayKey < day || d.DayKey >= start.AddDate(0, 0, n).Format(time.DateOnly) {
				continue
			}
			items := []recipe{}
			for _, e := range d.Recipes {
				items = append(items, e.brief())
			}
			for _, id := range d.CustomerRecipeIds {
				items = append(items, recipe{ID: id, Name: "Custom recipe"})
			}
			if d.TotalRecipeCount > len(items) {
				return nil, errors.New("incomplete calendar data")
			}
			result[d.DayKey] = items
		}
	}
	return result, nil
}

func (c *client) library(today time.Time, days int) (library, error) {
	l := library{Collections: []collection{}}
	if days < 1 || days > 365 {
		return l, errors.New("use 1 to 365 days")
	}
	type list struct {
		Title    string
		Chapters []struct{ Recipes []entry }
	}
	for _, kind := range []string{"custom", "managed"} {
		for page := 0; ; page++ {
			var data struct {
				Customlists, Managedlists []list
				Page                      struct{ TotalPages int }
			}
			path := fmt.Sprintf("/organize/%s/api/%s-list?page=%d", c.lang, kind, page)
			accept := "application/vnd.vorwerk.organize." + kind + "-list.mobile+json"
			if err := c.request("GET", path, accept, nil, &data); err != nil {
				return l, err
			}
			lists := data.Customlists
			if kind == "managed" {
				lists = data.Managedlists
			}
			for _, v := range lists {
				coll := collection{Name: v.Title, Source: kind, Recipes: []recipe{}}
				for _, ch := range v.Chapters {
					for _, r := range ch.Recipes {
						coll.Recipes = append(coll.Recipes, r.brief())
					}
				}
				l.Collections = append(l.Collections, coll)
			}
			if page+1 >= data.Page.TotalPages {
				break
			}
		}
	}
	recent, err := c.calendar(today.AddDate(0, 0, 1-days), days)
	l.Recent = recent
	return l, err
}
