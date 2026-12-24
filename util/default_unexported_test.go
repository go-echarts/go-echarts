package util

import "testing"

func TestSetDefaultValueUnexportedField(t *testing.T) {
	var cfg struct {
		private string `default:"hidden"`
		Public  string `default:"visible"`
	}
	SetDefaultValue(&cfg)
	if cfg.private != "" || cfg.Public != "visible" {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
}
