// Package cookidoo implements the Cookidoo integration.
package cookidoo

import (
	"errors"
	"github.com/ruipreis/life-cli/internal/cli"
	"github.com/spf13/cobra"
	"time"
)

func Command() *cobra.Command {
	group := &cobra.Command{Use: "cookidoo", Short: "Discover recipes and plan dinners"}
	add := func(use, description, effect string, args cobra.PositionalArgs) *cobra.Command {
		c := &cobra.Command{Use: use, Short: description, Args: args, Annotations: map[string]string{"effect": effect}, RunE: execute}
		c.Flags().String("country", "", "Account country")
		c.Flags().String("language", "", "Account locale")
		group.AddCommand(c)
		return c
	}
	add("check", "Verify login and calendar access", "read", cobra.NoArgs)
	add("shopping", "Read current recipes, ingredients and manual shopping items", "read", cobra.NoArgs)
	add("search QUERY", "Search the recipe catalogue", "read", cobra.ExactArgs(1))
	lib := add("library", "Read collections and recent calendar entries", "read", cobra.NoArgs)
	week := add("week", "Create a local dinner plan", "local-write", cobra.NoArgs)
	for _, cmd := range []*cobra.Command{lib, week} {
		cmd.Flags().Int("days", 14, "Calendar lookback in days (1–365)")
	}
	f := week.Flags()
	f.Int("length", 7, "Number of dinners (5 or 7)")
	f.String("start", "", "First date YYYY-MM-DD (default next Monday)")
	f.String("output", "week.json", "New draft path")
	f.StringArray("collection", nil, "Saved collection name (repeatable)")
	f.StringArray("theme", nil, "Search term (repeatable)")
	pub := add("publish [FILE]", "Preview calendar changes and complete shopping list replacement (default week.json)", "remote-write-with-confirmation", cobra.MaximumNArgs(1))
	pub.Flags().String("confirm", "", "Apply reviewed preview using its token")
	group.AddCommand(&cobra.Command{Use: "validate FILE", Short: "Check plan structure and dates offline", Args: cobra.ExactArgs(1), Annotations: map[string]string{"effect": "read"}, RunE: validate})
	return group
}

func execute(cmd *cobra.Command, args []string) error {
	f := cmd.Flags()
	country, _ := f.GetString("country")
	lang, _ := f.GetString("language")
	days, _ := f.GetInt("days")
	today, _ := time.Parse(time.DateOnly, time.Now().Format(time.DateOnly))
	var rows []Meal
	var err error
	file := "week.json"
	if cmd.Name() == "publish" {
		if len(args) > 0 {
			file = args[0]
		}
		rows, err = loadPlan(file, today)
		if err != nil {
			return err
		}
	}
	c, err := connect(cmd.Context(), country, lang)
	if err != nil {
		return err
	}
	var result any
	switch cmd.Name() {
	case "shopping":
		result, err = c.shopping()
	case "check":
		_, err = c.calendar(today, 1)
		result = map[string]bool{"connected": true}
	case "search":
		result, err = c.search(args[0])
	case "library":
		result, err = c.library(today, days)
	case "week":
		n, _ := f.GetInt("length")
		start, _ := f.GetString("start")
		themes, _ := f.GetStringArray("theme")
		collections, _ := f.GetStringArray("collection")
		path, _ := f.GetString("output")
		first := today.AddDate(0, 0, 7-(int(today.Weekday())+6)%7)
		if start != "" {
			first, err = time.Parse(time.DateOnly, start)
		}
		if err != nil || first.Before(today) || (n != 5 && n != 7) {
			return errors.New("use 5 or 7 days starting today or later")
		}
		result, err = c.draft(today, first, days, n, themes, collections)
		if err == nil {
			err = save(path, result)
		}
	case "publish":
		token, _ := f.GetString("confirm")
		result, err = c.publish(rows, file, token)
	}
	if err != nil {
		return err
	}
	return cli.Result(cmd, result)
}
