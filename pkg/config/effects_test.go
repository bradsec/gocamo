package config

import (
	"slices"
	"testing"
)

func TestEffectListAndTag(t *testing.T) {
	for _, tt := range []struct {
		cfg  Config
		list []string
		tag  string
	}{
		{Config{}, nil, ""},
		{Config{AddNoise: true, AddEdge: true}, nil, "noise_edge_"},
		{Config{Effects: "dirt, worn,dirt"}, []string{"worn", "dirt"}, "worn_dirt_"},
		{Config{Effects: "scratch", EffectLevel: "medium"}, []string{"scratch"}, "scratch_"},
		{Config{Effects: "fabric", EffectLevel: "heavy", AddNoise: true}, []string{"fabric"}, "noise_fabric_heavy_"},
	} {
		got, err := tt.cfg.EffectList()
		if err != nil || !slices.Equal(got, tt.list) {
			t.Errorf("EffectList() for %q = %v, %v, want %v", tt.cfg.Effects, got, err, tt.list)
		}
		if tag := tt.cfg.EffectTag(); tag != tt.tag {
			t.Errorf("EffectTag() for %q = %q, want %q", tt.cfg.Effects, tag, tt.tag)
		}
	}
}

func TestValidateResources_Effects(t *testing.T) {
	for _, tt := range []struct {
		effects, level string
		ok             bool
	}{
		{"", "", true}, {"", "medium", true}, {"worn,scratch", "heavy", true},
		{"rust", "medium", false}, {"worn", "extreme", false}, {"", "heavy", false},
	} {
		cfg := Config{Width: 10, Height: 10, PatternType: "blob", Effects: tt.effects, EffectLevel: tt.level}
		if err := cfg.ValidateResources(); (err == nil) != tt.ok {
			t.Errorf("effects %q level %q: %v, want ok %v", tt.effects, tt.level, err, tt.ok)
		}
	}
}
