package regibox

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/ruipreis/life-cli/internal/cli"
	"github.com/ruipreis/life-cli/internal/service"
	"github.com/spf13/cobra"
)

func Command() *cobra.Command {
	g := &cobra.Command{Use: "regibox", Short: "RegiBox classes and reservations"}
	for _, def := range []struct{ name, desc string }{
		{"login", "Verify club login"}, {"schedule", "List classes on a date or Monday through Sunday"}, {"bookings", "List upcoming reservations"}, {"book", "Reserve a class"}, {"cancel", "Cancel a reservation"}} {
		write := def.name == "book" || def.name == "cancel"
		c := service.Add(g, def.name, def.desc, cobra.NoArgs, write, run)
		if write || def.name == "schedule" {
			c.Flags().String("date", "", "YYYY-MM-DD in Lisbon (schedule defaults to today)")
		}
		if def.name == "schedule" {
			c.Flags().Bool("week", false, "Show the week containing this date")
		}
		if write {
			c.Flags().String("time", "", "Class start in HH:MM")
			c.Flags().String("class", "", "Exact class name when multiple classes start together")
			c.MarkFlagRequired("date")
			c.MarkFlagRequired("time")
		}
	}
	return g
}

func run(cmd *cobra.Command, _ []string) error {
	f := cmd.Flags()
	date, _ := f.GetString("date")
	at, _ := f.GetString("time")
	name, _ := f.GetString("class")
	week, _ := f.GetBool("week")
	token, _ := f.GetString("confirm")
	loc, err := time.LoadLocation("Europe/Lisbon")
	if err != nil {
		return err
	}
	if date == "" && cmd.Name() == "schedule" {
		date = time.Now().In(loc).Format(time.DateOnly)
	}
	var day time.Time
	if cmd.Name() == "schedule" || cmd.Name() == "book" || cmd.Name() == "cancel" {
		day, err = time.ParseInLocation(time.DateOnly, date, loc)
		if err != nil {
			return errors.New("use YYYY-MM-DD")
		}
		if cmd.Name() != "schedule" {
			t, err := time.ParseInLocation("2006-01-02 15:04", date+" "+at, loc)
			if err != nil || len(at) != 5 || !t.After(time.Now()) {
				return errors.New("use a future date and HH:MM")
			}
		}
	}
	cfg, err := service.Config("REGIBOX")
	if err != nil {
		return err
	}
	if !regexp.MustCompile("^[0-9]+$").MatchString(cfg["BOX"]) {
		return errors.New("set REGIBOX_BOX to your numeric club ID")
	}
	s, err := login(cmd.Context(), cfg)
	if err != nil {
		return err
	}
	var result any
	switch cmd.Name() {
	case "login":
		result = map[string]bool{"connected": true}
	case "bookings":
		result, err = s.bookings()
	case "schedule":
		n := 1
		if week {
			day = day.AddDate(0, 0, -((int(day.Weekday()) + 6) % 7))
			n = 7
		}
		days := map[string][]class{}
		for i := range n {
			d := day.AddDate(0, 0, i)
			items, e := s.classes(d)
			if e != nil {
				return e
			}
			days[d.Format(time.DateOnly)] = items
		}
		result = days
	default:
		result, err = s.change(day, at, name, cmd.Name(), token)
	}
	if err != nil {
		return err
	}
	return cli.Result(cmd, result)
}

func find(items []class, at, name string) (class, error) {
	hits := []class{}
	for _, v := range items {
		if strings.HasPrefix(v.Time, at+" - ") && (name == "" || strings.EqualFold(name, v.Name)) {
			hits = append(hits, v)
		}
	}
	if len(hits) != 1 {
		return class{}, fmt.Errorf("matched %d classes. Check schedule and specify --class", len(hits))
	}
	return hits[0], nil
}
func (s *session) change(day time.Time, at, name, action, token string) (any, error) {
	items, err := s.classes(day)
	if err != nil {
		return nil, err
	}
	v, err := find(items, at, name)
	if err != nil {
		return nil, err
	}
	path := v.book
	if action == "cancel" {
		path = v.cancel
	}
	if path == "" || v.ID == "" || v.Booked == (action == "book") {
		return nil, errors.New("requested action unavailable for this class")
	}
	return service.Change(s.account, "regibox "+action, token, v, func() (any, error) {
		u, e := url.Parse(path)
		if e != nil || u.Query().Get("id_aula") != v.ID {
			return nil, errors.New("class ID mismatch")
		}
		raw, e := s.request(s.app+path, nil)
		if e != nil {
			return nil, e
		}
		var ack struct{ Success bool }
		if json.Unmarshal([]byte(raw), &ack) != nil || !ack.Success {
			return nil, errors.New("reservation was not acknowledged")
		}
		fresh, err := s.classes(day)
		if err != nil {
			return nil, err
		}
		after, err := find(fresh, at, v.Name)
		if err != nil || after.ID != v.ID || after.Booked != (action == "book") {
			return nil, errors.New("reservation change could not be verified")
		}
		return after, nil
	})
}
