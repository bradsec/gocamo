package config

import "testing"

func TestValidateResources_Style(t *testing.T) {
	for _, tt := range []struct {
		name string
		cfg  Config
		ok   bool
	}{
		{"none", Config{PatternType: "image", KValue: 4}, true},
		{"style", Config{PatternType: "image", KValue: 4, Style: "leaf"}, true},
		{"all guided", Config{PatternType: "image", KValue: 4, Style: "all", Guided: true}, true},
		{"unknown style", Config{PatternType: "image", KValue: 4, Style: "tiger"}, false},
		{"style without image", Config{PatternType: "woodland", KValue: 4, Style: "leaf"}, false},
		{"guided without style", Config{PatternType: "image", KValue: 4, Guided: true}, false},
		{"one color", Config{PatternType: "image", KValue: 1, Style: "leaf"}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			tt.cfg.Width, tt.cfg.Height = 100, 100
			if err := tt.cfg.ValidateResources(); (err == nil) != tt.ok {
				t.Errorf("ValidateResources() = %v, want ok %v", err, tt.ok)
			}
		})
	}
}
