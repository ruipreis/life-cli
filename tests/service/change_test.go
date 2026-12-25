package service_test

import (
	"github.com/ruipreis/life-cli/internal/service"
	"testing"
)

func TestScope(t *testing.T) {
	calls := 0
	apply := func() (any, error) { calls++; return true, nil }
	result, _ := service.Change("a", "update", "", 2, apply)
	token := result.(map[string]any)["token"].(string)
	for _, v := range []struct {
		account, action string
		qty             int
	}{{"b", "update", 2}, {"a", "remove", 2}, {"a", "update", 3}} {
		if _, err := service.Change(v.account, v.action, token, v.qty, apply); err == nil {
			t.Fatal(v)
		}
	}
	if calls != 0 {
		t.Fatal("unexpected write")
	}
	if _, err := service.Change("a", "update", token, 2, apply); err != nil || calls != 1 {
		t.Fatal("expected write")
	}
}
