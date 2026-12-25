package regibox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

const origin = "https://www.regibox.pt"
const loginDir = "/php8/app3/pwa/999999/pages/login/"

type session struct {
	ctx     context.Context
	account string
	app     string
	client  *http.Client
}

func (s *session) request(path string, form url.Values) (string, error) {
	method := "GET"
	if form != nil {
		method = "POST"
	}
	r, err := http.NewRequestWithContext(s.ctx, method, origin+path, strings.NewReader(form.Encode()))
	if err != nil {
		return "", errors.New("invalid RegiBox request")
	}
	if form != nil {
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Origin", origin)
		r.Header.Set("Referer", origin+loginDir+"index.php?lang=pt")
	}
	resp, err := s.client.Do(r)
	if err != nil {
		return "", errors.New("RegiBox unavailable")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("RegiBox HTTP %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	return string(b), err
}

func login(ctx context.Context, cfg map[string]string) (*session, error) {
	jar, _ := cookiejar.New(nil)
	box := cfg["BOX"]
	s := &session{ctx: ctx, app: "/php8/app3/pwa/" + box + "/", account: cfg["EMAIL"] + "/" + box, client: &http.Client{Jar: jar, Timeout: 25 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) > 4 || r.URL.Scheme != "https" || r.URL.Host != "www.regibox.pt" {
			return http.ErrUseLastResponse
		}
		return nil
	}}}
	if _, err := s.request(loginDir+"index.php?lang=pt", nil); err != nil {
		return nil, err
	}
	html, err := s.request(loginDir+"login.php?id_box="+box+"&type=direct&lang=pt&pwa=999999", nil)
	if err != nil {
		return nil, err
	}
	path, values, err := credentials(html, cfg)
	if err != nil {
		return nil, err
	}
	raw, err := s.request(path, values)
	if err != nil {
		return nil, err
	}
	var response struct {
		Action string
		ID     any
		V      any
	}
	if json.Unmarshal([]byte(raw), &response) != nil || response.Action != "verifica_acesso_fun" || fmt.Sprint(response.ID) != box {
		return nil, errors.New("RegiBox login failed. Check club ID and credentials")
	}
	_, err = s.request("/php8/app3/pwa/"+box+"/?pwa="+box+"&ignore=s&v="+url.QueryEscape(fmt.Sprint(response.V)), nil)
	return s, err
}

func credentials(html string, cfg map[string]string) (string, url.Values, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return "", nil, err
	}
	f := doc.Find("form[action*='verifica_acesso']").First()
	action := f.AttrOr("action", "")
	email := f.Find("input[type=text][name^=login]").AttrOr("name", "")
	password := f.Find("input[type=password][name^=password]").AttrOr("name", "")
	if !strings.HasPrefix(action, "scripts/verifica_acesso.php?") || email == "" || password == "" {
		return "", nil, errors.New("unrecognized RegiBox login form")
	}
	v := url.Values{}
	f.Find("input[type=hidden][name]").Each(func(_ int, i *goquery.Selection) { v.Set(i.AttrOr("name", ""), i.AttrOr("value", "")) })
	if v.Get("id_box") != cfg["BOX"] {
		return "", nil, errors.New("club mismatch")
	}
	v.Set(email, cfg["EMAIL"])
	v.Set(password, cfg["PASSWORD"])
	return loginDir + action, v, nil
}

func (s *session) classes(d time.Time) ([]class, error) {
	date := d.Format(time.DateOnly)
	raw, err := s.request(s.app+"pages/classes/classes_list.php?date="+date+"&type=1&plano=0&box=", nil)
	if err != nil {
		return nil, err
	}
	return parse(raw, date)
}
func (s *session) bookings() ([]class, error) {
	raw, err := s.request("/php8/app3/pages/classes/load_dots.php", nil)
	if err != nil {
		return nil, err
	}
	var dates map[string]json.RawMessage
	if json.Unmarshal([]byte(raw), &dates) != nil && strings.TrimSpace(raw) != "[]" {
		return nil, errors.New("invalid calendar response")
	}
	loc, _ := time.LoadLocation("Europe/Lisbon")
	now := time.Now().In(loc)
	keys := []string{}
	for date := range dates {
		if date >= now.Format(time.DateOnly) {
			keys = append(keys, date)
		}
	}
	sort.Strings(keys)
	out := []class{}
	for _, date := range keys {
		d, e := time.ParseInLocation(time.DateOnly, date, loc)
		if e != nil {
			return nil, e
		}
		list, e := s.classes(d)
		if e != nil {
			return nil, e
		}
		for _, v := range list {
			if v.Booked && date+" "+v.Time[:5] >= now.Format("2006-01-02 15:04") {
				out = append(out, v)
			}
		}
	}
	return out, nil
}
