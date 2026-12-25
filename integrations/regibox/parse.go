package regibox

import (
	"errors"
	"github.com/PuerkitoBio/goquery"
	"regexp"
	"strconv"
	"strings"
)

type class struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Date         string `json:"date"`
	Time         string `json:"time"`
	Coach        string `json:"coach,omitempty"`
	Capacity     int    `json:"capacity"`
	Enrolled     int    `json:"enrolled"`
	Status       string `json:"status,omitempty"`
	Booked       bool   `json:"booked"`
	Available    bool   `json:"available"`
	book, cancel string
}

func capture(raw, pattern string) string {
	m := regexp.MustCompile(pattern).FindStringSubmatch(raw)
	if len(m) < 2 {
		return ""
	}
	return strings.TrimSpace(m[1])
}
func parse(raw, date string) ([]class, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(raw))
	if err != nil {
		return nil, err
	}
	items := []class{}
	cards := doc.Find(".a_aula")
	cards.Each(func(_ int, node *goquery.Selection) {
		field := func(sel string) string { return strings.Join(strings.Fields(node.Find(sel).First().Text()), " ") }
		v := class{Date: date, Name: field(".a_nome_aula"), Coach: field(".a_prof"), Status: field(".a_linha_insc button")}
		v.Time = capture(field(".a_hora"), `(\d\d:\d\d - \d\d:\d\d)`)
		count := field(".a_insc")
		v.Enrolled, _ = strconv.Atoi(capture(count, `(\d+) de \d+`))
		v.Capacity, _ = strconv.Atoi(capture(count, `\d+ de (\d+)`))
		v.ID = capture(node.Find("a[href*='class_details']").AttrOr("href", ""), `[?&]id=(\d+)`)
		action := node.Find(".a_linha_insc button[onclick]").AttrOr("onclick", "")
		v.book = capture(action, `book_class\s*\('(pages/classes/scripts/book_classes\.php\?[^']+)'`)
		v.cancel = capture(action, `cancel_class\s*\('(pages/classes/scripts/cancel_class\.php\?[^']+)'`)
		v.Booked = v.cancel != "" || strings.Contains(strings.ToUpper(v.Status), "CANCELAR")
		v.Available = v.book != "" && !v.Booked
		if v.Time != "" && v.Name != "" {
			items = append(items, v)
		}
	})
	if cards.Length() != len(items) || len(items) == 0 && doc.Find(".a_remaining").Length() == 0 && !regexp.MustCompile(`(?i)(sem aulas|não (?:há|tens|existem) aulas|nenhuma aula)`).MatchString(raw) {
		return nil, errors.New("unrecognized RegiBox schedule")
	}
	return items, nil
}
