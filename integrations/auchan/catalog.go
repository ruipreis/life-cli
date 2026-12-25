package auchan

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

const base = "https://www.auchan.pt"

var productPath = regexp.MustCompile(`^/pt/[^?#]+/([0-9]+)\.html$`)

func link(path string, product bool) (string, error) {
	u, err := url.Parse(path)
	if err != nil || u.User != nil || u.Host != "" && u.Host != "www.auchan.pt" || u.Scheme != "" && u.Scheme != "https" || !strings.HasPrefix(u.Path, "/pt/") || strings.ContainsAny(u.Path, "\\") || strings.Contains(u.Path, "..") || u.RawQuery != "" || u.Fragment != "" {
		return "", errors.New("expected an Auchan Portugal /pt/ path")
	}
	if product && !productPath.MatchString(u.Path) || !product && !strings.HasSuffix(u.Path, "/") {
		return "", errors.New("expected a product .html URL or category ending in /")
	}
	return base + u.EscapedPath(), nil
}

func catalog(ctx context.Context, target string, detail bool) (any, error) {
	h := http.Client{Timeout: 25 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) > 4 || r.URL.Scheme != "https" || r.URL.Host != "www.auchan.pt" {
			return http.ErrUseLastResponse
		}
		return nil
	}}
	req, err := http.NewRequestWithContext(ctx, "GET", target, nil)
	if err != nil {
		return nil, err
	}
	resp, err := h.Do(req)
	if err != nil {
		return nil, errors.New("Auchan catalogue unavailable")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("catalogue HTTP %d", resp.StatusCode)
	}
	doc, err := goquery.NewDocumentFromReader(io.LimitReader(resp.Body, 12<<20))
	if err != nil {
		return nil, err
	}
	if detail {
		return product(doc, target)
	}
	return products(doc)
}

type listing struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Price string `json:"price"`
	Unit  string `json:"price_per_unit"`
	URL   string `json:"url"`
	Image string `json:"image,omitempty"`
	Badge string `json:"badge,omitempty"`
}

func text(s *goquery.Selection) string { return strings.Join(strings.Fields(s.First().Text()), " ") }
func products(doc *goquery.Document) ([]listing, error) {
	items := []listing{}
	doc.Find(".product-tile, .b-product_tile").Each(func(_ int, t *goquery.Selection) {
		a := t.Find(".pdp-link a, a[href*='.html']").First()
		path, err := link(a.AttrOr("href", ""), true)
		if err != nil {
			return
		}
		price := t.Find(".sales .value,.price-sales").First()
		img := t.Find("img").First()
		items = append(items, listing{ID: t.AttrOr("data-pid", strings.TrimSuffix(path[strings.LastIndex(path, "/")+1:], ".html")), Name: text(t.Find(".pdp-link a,.product-name,.b-product_tile-name")), Price: price.AttrOr("content", text(price)), Unit: text(t.Find("[class*=price-per-unit]")), URL: path, Image: img.AttrOr("data-src", img.AttrOr("src", "")), Badge: text(t.Find("[class*=promo-badge]"))})
	})
	if len(items) == 0 && doc.Find(".no-results,.search-no-results,[class*=no-result]").Length() == 0 {
		return nil, errors.New("no recognizable product grid")
	}
	return items, nil
}
func product(doc *goquery.Document, path string) (any, error) {
	var item map[string]any
	doc.Find("script[type='application/ld+json']").Each(func(_ int, s *goquery.Selection) {
		var data map[string]any
		if json.Unmarshal([]byte(s.Text()), &data) != nil || data["@type"] != "Product" {
			return
		}
		offers, _ := data["offers"].(map[string]any)
		brand, _ := data["brand"].(map[string]any)
		item = map[string]any{"name": data["name"], "id": data["sku"], "url": path, "description": data["description"], "brand": brand["name"], "image": data["image"], "price": offers["price"], "currency": offers["priceCurrency"], "availability": offers["availability"]}
	})
	if item == nil {
		return nil, errors.New("product details unavailable")
	}
	return item, nil
}
