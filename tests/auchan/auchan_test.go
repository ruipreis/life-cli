package auchan_test

import (
	"bytes"
	"github.com/ruipreis/life-cli/integrations/auchan"
	"github.com/ruipreis/life-cli/internal/cli"
	"io"
	"net/http"
	"strings"
	"testing"
)

type transport struct{}

func (transport) RoundTrip(r *http.Request) (*http.Response, error) {
	html := `<div class="product-tile" data-pid="123"><div class="pdp-link"><a href="/pt/rice/123.html">Rice</a></div><span class="sales"><span class="value" content="1.99"></span></span></div>`
	if strings.HasSuffix(r.URL.Path, ".html") {
		html = `<script type="application/ld+json">{"@type":"Product","sku":"123","name":"Rice","offers":{"price":"1.99"}}</script>`
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(html)), Header: http.Header{}}, nil
}
func TestCatalog(t *testing.T) {
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	http.DefaultTransport = transport{}
	for _, args := range [][]string{{"search", "rice"}, {"category", "/pt/rice/"}, {"product", "/pt/rice/123.html"}, {"product", "https://example.org/pt/rice/123.html"}, {"update", "123", "--quantity", "-1"}} {
		root := cli.Root(auchan.Command())
		root.SetArgs(append([]string{"auchan"}, args...))
		var out bytes.Buffer
		root.SetOut(&out)
		err := root.Execute()
		if strings.Contains(args[1], "example.org") || args[0] == "update" {
			if err == nil {
				t.Fatal(args)
			}
			continue
		}
		if err != nil || !strings.Contains(out.String(), "Rice") || !strings.Contains(out.String(), "1.99") {
			t.Fatal(args, err, out.String())
		}
	}
}
