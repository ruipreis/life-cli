package regibox_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/ruipreis/life-cli/integrations/regibox"
	"github.com/ruipreis/life-cli/internal/cli"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestReservation(t *testing.T) {
	for k, v := range map[string]string{"EMAIL": "example@example.org", "PASSWORD": "fake", "BOX": "55"} {
		t.Setenv("REGIBOX_"+k, v)
	}
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	booked := false
	writes := 0
	http.DefaultTransport = transport(func(r *http.Request) (*http.Response, error) {
		var body string
		switch {
		case strings.HasSuffix(r.URL.Path, "/login/login.php"):
			body = `<form action="scripts/verifica_acesso.php?id_box=55"><input type=hidden name=id_box value=55><input type=text name=login123><input type=password name=password123></form>`
		case strings.HasSuffix(r.URL.Path, "/verifica_acesso.php"):
			if r.PostFormValue("login123") != "example@example.org" || r.PostFormValue("password123") != "fake" {
				t.Fatal("missing dynamic credentials")
			}
			body = `{"action":"verifica_acesso_fun","id":55,"v":"1"}`
		case strings.HasSuffix(r.URL.Path, "/classes/classes_list.php"):
			action := `book_class ('pages/classes/scripts/book_classes.php?id_aula=22')`
			if booked {
				action = `cancel_class('pages/classes/scripts/cancel_class.php?id_aula=22')`
			}
			body = fmt.Sprintf(`<div class="a_aula"><div class="a_nome_aula">Yoga</div><div class="a_hora">09:00 - 10:00</div><div class="a_insc">2 de 8</div><a href="/class_details/?id=22"></a><div class="a_linha_insc"><button onclick="%s"></button></div></div>`, action)
		case strings.HasSuffix(r.URL.Path, "/book_classes.php"):
			booked = true
			writes++
			body = `{"success":true}`
		case strings.HasSuffix(r.URL.Path, "/cancel_class.php"):
			booked = false
			writes++
			body = `{"success":true}`
		case strings.HasSuffix(r.URL.Path, "/load_dots.php"):
			body = `{"2099-01-01":["red"]}`
		case strings.HasSuffix(r.URL.Path, "/login/index.php"), strings.HasSuffix(r.URL.Path, "/55/"):
		default:
			t.Fatal(r.URL.Path)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}, nil
	})
	run := func(args ...string) (string, error) {
		root := cli.Root(regibox.Command())
		root.SetArgs(append([]string{"regibox"}, args...))
		var out bytes.Buffer
		root.SetOut(&out)
		err := root.Execute()
		return out.String(), err
	}
	booked = true
	if out, err := run("bookings"); err != nil || !strings.Contains(out, "09:00") {
		t.Fatal(out, err)
	}
	booked = false
	if out, err := run("schedule", "--week"); err != nil || strings.Count(out, "Yoga") != 7 {
		t.Fatal(out, err)
	}
	for i, verb := range []string{"book", "cancel"} {
		args := []string{verb, "--date", time.Now().AddDate(0, 0, 2).Format(time.DateOnly), "--time", "09:00"}
		out, err := run(args...)
		if err != nil || strings.Contains(out, "php") || writes != i {
			t.Fatal(out, err)
		}
		var p struct{ Data struct{ Token string } }
		if json.Unmarshal([]byte(out), &p) != nil || p.Data.Token == "" {
			t.Fatal(out)
		}
		if _, err := run(append(args, "--confirm", "wrong")...); err == nil || writes != i {
			t.Fatal("stale confirmation")
		}
		if _, err := run(append(args, "--confirm", p.Data.Token)...); err != nil || writes != i+1 || booked != (i == 0) {
			t.Fatal(err)
		}
	}
}
