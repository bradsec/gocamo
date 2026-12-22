package config

import "testing"

func TestReviewWhitespace(t *testing.T) {
	if _, err := cleanColorString("ff 0000,00ff00"); err == nil {
		t.Error("accepted internal space")
	}
	if got, err := cleanColorString("\tff0000 ,\t00ff00\t"); err != nil || got != "ff0000,00ff00" {
		t.Errorf("got %q, %v", got, err)
	}
}
