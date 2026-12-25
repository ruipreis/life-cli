package auchan

import (
	"strings"
	"testing"
)

func TestLoginError(t *testing.T) {
	err := loginError("private@example.org Ups! A sua conta está\n congelada. Por favor entre em contacto com o Suporte Auchan.")
	if err == nil || !strings.Contains(err.Error(), "frozen") || strings.Contains(err.Error(), "@") {
		t.Fatal(err)
	}
	if loginError("Aceda à sua conta") != nil {
		t.Fatal("normal sign-in page")
	}
}
