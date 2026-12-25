package auchan

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/ruipreis/life-cli/internal/service"
)

const loginURL = base + "/on/demandware.store/Sites-AuchanPT-Site/pt_PT/Login-OAuthLogin?oauthProvider=Salesforce&oauthLoginTargetEndPoint=0"

func literal(v any) string { b, _ := json.Marshal(v); return string(b) }

func account(parent context.Context, cfg map[string]string, action, arg string, qty float64, token string) (any, error) {
	ctx, closeBrowser := chromedp.NewContext(parent, chromedp.WithErrorf(func(string, ...any) {}))
	defer closeBrowser()
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	// Fill only the expected Salesforce form, without including credentials in errors.
	var trusted bool
	if err := chromedp.Run(ctx, chromedp.Navigate(loginURL), chromedp.WaitVisible("#uname1", chromedp.ByQuery), chromedp.Evaluate(`location.origin==="https://login.auchan.pt" && location.pathname.startsWith("/authorization")`, &trusted)); err != nil || !trusted {
		return nil, errors.New("Auchan login page unavailable. Check Chrome installation")
	}
	if err := chromedp.Run(ctx, chromedp.SendKeys("#uname1", cfg["EMAIL"], chromedp.ByQuery), chromedp.SendKeys("#pwd1", cfg["PASSWORD"], chromedp.ByQuery), chromedp.Click("#btnSubmit_login", chromedp.ByQuery)); err != nil {
		return nil, errors.New("Auchan did not complete sign-in")
	}
	if err := waitForLogin(ctx); err != nil {
		return nil, err
	}
	if action == "login" {
		return map[string]bool{"connected": true}, nil
	}
	if action == "orders" || action == "order" {
		return orders(ctx, arg)
	}
	before, err := cart(ctx)
	if err != nil || action == "cart" {
		return before, err
	}
	id := arg
	var details any
	if action == "add" {
		id = strings.TrimSuffix(arg[strings.LastIndex(arg, "/")+1:], ".html")
		details, err = catalog(ctx, arg, true)
		if err != nil {
			return nil, err
		}
		if fmt.Sprint(details.(map[string]any)["id"]) != id {
			return nil, errors.New("product ID mismatch")
		}
	}
	current, found, err := before.quantity(id)
	if err != nil {
		return nil, err
	}
	if action != "add" && !found {
		return nil, errors.New("product absent from cart")
	}
	target := qty
	if action == "add" {
		target += current
	}
	state := map[string]any{"id": id, "product": details, "cart": before, "target_quantity": target}
	return service.Change(cfg["EMAIL"], "auchan "+action, token, state, func() (any, error) {
		if action == "add" {
			var clicked bool
			expr := `(()=>{const b=document.querySelector('button.auc-js-add-to-cart[data-pid="'+` + literal(id) + `+'"]');if(!b||b.disabled)return false;b.click();return true})()`
			if err := chromedp.Run(ctx, chromedp.Navigate(arg), chromedp.Evaluate(expr, &clicked)); err != nil || !clicked {
				return nil, errors.New("add button unavailable")
			}
			after, err := waitCart(ctx, id, current+1)
			if err != nil || qty == 1 {
				return after, err
			}
		}
		var clicked bool
		expr := `(()=>{const row=Array.from(document.querySelectorAll(".product-info")).find(r=>(r.dataset.pid||r.querySelector("[data-pid]")?.dataset.pid)===` + literal(id) + `);if(!row)return false;
 if(` + literal(action == "remove") + `){const b=row.querySelector(".remove-product,button[class*=remove],.remove");if(!b)return false;b.click();return true}
 const input=row.querySelector("input.auc-js-update-product-quantity");if(!input)return false;
 Object.getOwnPropertyDescriptor(HTMLInputElement.prototype,"value").set.call(input,` + literal(target) + `);
 for(const e of ["input","change","blur"])input.dispatchEvent(new Event(e,{bubbles:true}));return true})()`
		if err := chromedp.Run(ctx, chromedp.Evaluate(expr, &clicked)); err != nil || !clicked {
			return nil, errors.New("cart control unavailable")
		}
		return waitCart(ctx, id, target)
	})
}

type line struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Qty   string `json:"quantity"`
	Price string `json:"price"`
}
type basket struct {
	Items []line `json:"items"`
	Total string `json:"total"`
	Empty bool   `json:"empty"`
}

func (b basket) quantity(id string) (float64, bool, error) {
	var q float64
	found := false
	for _, l := range b.Items {
		if l.ID != id {
			continue
		}
		v, err := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(l.Qty), ",", "."), 64)
		if found || err != nil || v <= 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			return 0, false, errors.New("ambiguous cart quantity")
		}
		q, found = v, true
	}
	return q, found, nil
}

const helpers = `const txt=(e,s)=>e.querySelector(s)?.textContent.trim().replace(/\s+/g," ")||"",all=s=>Array.from(document.querySelectorAll(s));`

func cart(ctx context.Context) (basket, error) {
	var b basket
	expr := `(()=>{` + helpers + `return {items:all(".product-info").map(r=>({id:r.dataset.pid||r.querySelector("[data-pid]")?.dataset.pid||"",name:txt(r,".line-item-name,.auc-cart__product-title,[class*=name]"),quantity:r.querySelector("input[class*=quantity],input[name*=quantity],.quantity-stepper input")?.value||txt(r,"[class*=quantity]"),price:txt(r,"[class*=price]")})),total:txt(document,".auc-cart-value__total,.grand-total .value,.order-total"),empty:!!document.querySelector(".cart-empty,.empty-cart,.auc-cart__empty")||/carrinho (está )?vazio/i.test(document.body.innerText)}})()`
	if err := chromedp.Run(ctx, chromedp.Navigate(base+"/pt/carrinho-compras"), chromedp.Evaluate(expr, &b)); err != nil || len(b.Items) == 0 && !b.Empty {
		return b, errors.New("could not read cart")
	}
	for _, i := range b.Items {
		if i.ID == "" || i.Name == "" {
			return b, errors.New("incomplete cart data")
		}
	}
	return b, nil
}
func waitCart(ctx context.Context, id string, target float64) (basket, error) {
	for range 3 {
		if err := chromedp.Run(ctx, chromedp.Sleep(1500*time.Millisecond)); err != nil {
			break
		}
		b, err := cart(ctx)
		if err != nil {
			return b, err
		}
		q, found, err := b.quantity(id)
		if err != nil {
			return b, err
		}
		if target == 0 && !found || found && math.Abs(q-target) < 1e-6 {
			return b, nil
		}
	}
	return basket{}, errors.New("cart change could not be verified")
}
func orders(ctx context.Context, id string) (any, error) {
	path := "/pt/historico-encomendas"
	expr := `return all(".auc-orders__order-card").map(r=>{const a=r.closest("a[href*=orderID]")||r.querySelector("a[href*=orderID]")||r.parentElement.querySelector("a[href*=orderID]");return {id:a?new URL(a.href).searchParams.get("orderID"):null,number:txt(r,".auc-orders__order-number"),date:txt(r,".auc-orders--date")+" "+txt(r,".auc-orders--month"),products:txt(r,".auc-orders__order-products"),price:txt(r,".auc-orders--price")}})`
	if id != "" {
		path = "/pt/detalhes-encomenda?orderID=" + id
		expr = `return {number:txt(document,".auc-orders__order-number"),date:txt(document,".auc-orders__order-date"),total:txt(document,".auc-orders--price"),delivery:txt(document,".auc-orders--delivery-info"),items:all(".auc-orders__product-card").map(r=>({name:txt(r,".auc-orders--product-name,.auc-orders__product-name"),quantity:txt(r,".auc-orders__product-quantity"),price:txt(r,".auc-orders__product-price")}))}`
	}
	var result any
	if err := chromedp.Run(ctx, chromedp.Navigate(base+path), chromedp.Evaluate("(()=>{"+helpers+expr+"})()", &result)); err != nil {
		return nil, errors.New("order page unavailable")
	}
	if id != "" && len(result.(map[string]any)["items"].([]any)) == 0 {
		return nil, errors.New("order unavailable")
	}
	return result, nil
}

// A page-scoped JS poll is lost during the cross-origin OAuth redirect.
func waitForLogin(ctx context.Context) error {
	timeout, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	for timeout.Err() == nil {
		var state struct {
			Ready   bool
			Message string
		}
		const probe = `({ready: location.origin==="https://www.auchan.pt" && document.readyState==="complete" && !location.pathname.includes("Login-OAuth"),
 message: location.origin==="https://login.auchan.pt" ? document.body?.innerText || "" : ""})`
		if err := chromedp.Run(timeout, chromedp.Evaluate(probe, &state)); err == nil {
			if state.Ready {
				return nil
			}
			if err := loginError(state.Message); err != nil {
				return err
			}
		}
		select {
		case <-timeout.Done():
		case <-time.After(300 * time.Millisecond):
		}
	}
	return errors.New("Auchan did not complete sign-in")
}

// Only report recognized failures. Page text may include account details.
func loginError(message string) error {
	normalized := strings.ToLower(strings.Join(strings.Fields(message), " "))
	if strings.Contains(normalized, "conta está congelada") || strings.Contains(normalized, "account is frozen") {
		return errors.New("Auchan account is frozen. Contact Auchan support before retrying")
	}
	return nil
}
