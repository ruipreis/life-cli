package cookidoo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"golang.org/x/oauth2"
)

const issuer = "https://ciam.prod.cookidoo.vorwerk-digital.com"
const callback = "com.vorwerk.cookidoo://code-grant"

type client struct {
	ctx                               context.Context
	http                              *http.Client
	base, lang, country, email, token string
}

func connect(ctx context.Context, country, lang string) (*client, error) {
	env, err := godotenv.Read(".env")
	if err != nil && !os.IsNotExist(err) {
		return nil, errors.New("cannot parse .env")
	}
	get := func(key, alt string) string {
		for _, v := range []string{os.Getenv("COOKIDOO_" + key), env["COOKIDOO_"+key], alt} {
			if v != "" {
				return v
			}
		}
		return ""
	}
	legacy := func(k string) string {
		if v := os.Getenv(k); v != "" {
			return v
		}
		return env[k]
	}
	email, password := get("EMAIL", legacy("EMAIL")), get("PASSWORD", legacy("PASSWORD"))
	if email == "" || password == "" {
		return nil, errors.New("set COOKIDOO_EMAIL and COOKIDOO_PASSWORD")
	}
	if country == "" {
		country = get("COUNTRY", "pt")
	}
	if lang == "" {
		lang = get("LANGUAGE", "pt-PT")
	}
	if markets[country] == "" || !regexp.MustCompile("^[a-z]{2}(-[A-Za-z]{2,4})?$").MatchString(lang) {
		return nil, errors.New("invalid country or locale")
	}
	jar, _ := cookiejar.New(nil)
	h := &http.Client{Timeout: 30 * time.Second, Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	c := &client{ctx: ctx, http: h, email: email, country: country, lang: lang, base: "https://" + markets[country]}
	return c, c.login(password)
}

// Only follow login redirects on the identity provider. Never replay a POST.
func (c *client) loginPage(target string, form url.Values, state string) (string, error) {
	for range 12 {
		if !strings.HasPrefix(target, issuer+"/") && !(state == "" && form == nil && strings.HasPrefix(target, "https://eu.login.vorwerk.com/")) {
			return "", errors.New("unexpected login origin")
		}
		method := "GET"
		if form != nil {
			method = "POST"
		}
		req, err := http.NewRequestWithContext(c.ctx, method, target, strings.NewReader(form.Encode()))
		if err != nil {
			return "", errors.New("invalid login endpoint")
		}
		req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 Chrome/131.0.0.0 Safari/537.36")
		if form != nil {
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
		resp, err := c.http.Do(req)
		if err != nil {
			return "", errors.New("identity provider unreachable")
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
		resp.Body.Close()
		if err != nil {
			return "", errors.New("cannot read login response")
		}
		if resp.StatusCode == 200 && state == "" {
			return string(body), nil
		}
		if resp.StatusCode < 300 || resp.StatusCode >= 400 {
			return "", fmt.Errorf("login failed (HTTP %d)", resp.StatusCode)
		}
		u, err := resp.Location()
		if err != nil {
			return "", errors.New("invalid login redirect")
		}
		if strings.HasPrefix(u.String(), callback+"?") {
			q := u.Query()
			if state == "" || len(q["state"]) != 1 || q.Get("state") != state || len(q["code"]) != 1 || q.Get("code") == "" {
				return "", errors.New("invalid OAuth callback")
			}
			return q.Get("code"), nil
		}
		target = u.String()
		form = nil
	}
	return "", errors.New("too many login redirects")
}

func (c *client) login(password string) error {
	doc, err := c.loginPage(issuer+"/.well-known/openid-configuration", nil, "")
	if err != nil {
		return err
	}
	var oidc map[string]any
	if json.Unmarshal([]byte(doc), &oidc) != nil {
		return errors.New("invalid discovery document")
	}
	auth, _ := oidc["authorization_endpoint"].(string)
	token, _ := oidc["token_endpoint"].(string)
	if !strings.HasPrefix(token, issuer+"/") {
		return errors.New("unexpected token origin")
	}
	config := oauth2.Config{ClientID: "mobile-android", RedirectURL: callback, Scopes: strings.Fields("openid profile email offline offline_access"), Endpoint: oauth2.Endpoint{AuthURL: auth, TokenURL: token, AuthStyle: oauth2.AuthStyleInParams}}
	state, verifier := oauth2.GenerateVerifier(), oauth2.GenerateVerifier()
	page, err := c.loginPage(config.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier), oauth2.SetAuthURLParam("market", c.country), oauth2.SetAuthURLParam("ui_locales", c.lang)), nil, "")
	if err != nil {
		return err
	}
	input := regexp.MustCompile(`<input[^>]*name=["']requestId["'][^>]*>`).FindString(page)
	id := regexp.MustCompile(`value=["']([^"']+)["']`).FindStringSubmatch(input)
	if len(id) != 2 {
		return errors.New("login form missing request ID")
	}
	code, err := c.loginPage(issuer+"/login-srv/login", url.Values{"requestId": {id[1]}, "username": {c.email}, "password": {password}}, state)
	if err != nil {
		return err
	}
	t, err := config.Exchange(context.WithValue(c.ctx, oauth2.HTTPClient, c.http), code, oauth2.VerifierOption(verifier))
	if err != nil {
		return errors.New("OAuth token exchange failed")
	}
	c.token = t.AccessToken
	return nil
}

func (c *client) request(method, path, accept string, input, out any) error {
	var body bytes.Buffer
	if input != nil {
		if err := json.NewEncoder(&body).Encode(input); err != nil {
			return err
		}
	}
	req, err := http.NewRequestWithContext(c.ctx, method, c.base+path, &body)
	if err != nil {
		return errors.New("invalid Cookidoo path")
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	if accept == "" {
		accept = "application/json"
	}
	req.Header.Set("Accept", accept)
	if input != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return errors.New("Cookidoo connection failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("%s %s returned HTTP %d", method, req.URL.Path, resp.StatusCode)
	}
	if out == nil {
		_, err = io.Copy(io.Discard, resp.Body)
		return err
	}
	if err = json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("invalid response for %s: %w", req.URL.Path, err)
	}
	return nil
}
