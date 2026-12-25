package auchan

import (
	"errors"
	"github.com/ruipreis/life-cli/internal/cli"
	"github.com/ruipreis/life-cli/internal/service"
	"github.com/spf13/cobra"
	"math"
	"net/url"
	"regexp"
)

func Command() *cobra.Command {
	g := &cobra.Command{Use: "auchan", Short: "Auchan Portugal catalogue and cart (experimental)"}
	add := func(use, desc string, n int, write bool) *cobra.Command {
		return service.Add(g, use, desc, cobra.ExactArgs(n), write, run)
	}
	add("search QUERY", "Search for products", 1, false)
	add("category PATH", "Browse a /pt/ category", 1, false)
	add("product URL", "Show product details", 1, false)
	add("login", "Check account login", 0, false)
	add("orders", "List recent orders", 0, false)
	add("order ID", "Read one order using its order ID", 1, false)
	add("cart", "Read cart contents", 0, false)
	add("add URL", "Add product units to the cart", 1, true).Flags().Int("quantity", 1, "Units to add")
	set := add("update ID", "Set cart quantity", 1, true)
	set.Flags().Float64("quantity", 0, "Target quantity")
	set.MarkFlagRequired("quantity")
	add("remove ID", "Remove a product from the cart", 1, true)
	return g
}
func run(c *cobra.Command, args []string) error {
	action := c.Name()
	var arg string
	if len(args) > 0 {
		arg = args[0]
	}
	var err error
	var result any
	qty := 0.0
	switch action {
	case "search":
		arg = base + "/pt/pesquisa/?q=" + url.QueryEscape(arg)
	case "category", "product", "add":
		arg, err = link(arg, action != "category")
	case "order", "update", "remove":
		if !regexp.MustCompile("^[A-Za-z0-9_-]+$").MatchString(arg) {
			return errors.New("invalid ID")
		}
	}
	if err != nil {
		return err
	}
	if action == "add" {
		n, _ := c.Flags().GetInt("quantity")
		qty = float64(n)
	}
	if action == "update" {
		qty, _ = c.Flags().GetFloat64("quantity")
	}
	if (action == "add" || action == "update") && (qty <= 0 || math.IsNaN(qty) || math.IsInf(qty, 0)) {
		return errors.New("quantity must be positive")
	}
	switch action {
	case "search", "category", "product":
		result, err = catalog(c.Context(), arg, action == "product")
	default:
		cfg, e := service.Config("AUCHAN")
		if e != nil {
			return e
		}
		token, _ := c.Flags().GetString("confirm")
		result, err = account(c.Context(), cfg, action, arg, qty, token)
	}
	if err != nil {
		return err
	}
	return cli.Result(c, result)
}
