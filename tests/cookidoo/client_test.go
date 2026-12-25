package cookidoo_test

import (
	"encoding/json"
	"os"
	"testing"
)

func TestLiveLogin(t *testing.T) {
	if os.Getenv("LIFE_LIVE") != "1" {
		t.Skip("opt in only")
	}
	out, err := run("search", "frango")
	if err != nil {
		t.Fatal(err)
	}
	var result struct{ Data []any }
	if err = json.Unmarshal(out, &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Data) == 0 {
		t.Fatal("expected recipe results")
	}
}
