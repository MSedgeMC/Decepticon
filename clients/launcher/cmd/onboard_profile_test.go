package cmd

import "testing"

func TestDefaultModelProfileUsesConfiguredValue(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		want string
	}{
		{name: "configured max", env: map[string]string{"DECEPTICON_MODEL_PROFILE": "max"}, want: "max"},
		{name: "configured test", env: map[string]string{"DECEPTICON_MODEL_PROFILE": "test"}, want: "test"},
		{name: "configured eco", env: map[string]string{"DECEPTICON_MODEL_PROFILE": "eco"}, want: "eco"},
		{name: "normalizes whitespace and case", env: map[string]string{"DECEPTICON_MODEL_PROFILE": " MAX "}, want: "max"},
		{name: "unset defaults to eco", env: nil, want: "eco"},
		{name: "empty defaults to eco", env: map[string]string{"DECEPTICON_MODEL_PROFILE": ""}, want: "eco"},
		{name: "unknown defaults to eco", env: map[string]string{"DECEPTICON_MODEL_PROFILE": "custom"}, want: "eco"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := defaultModelProfile(tt.env); got != tt.want {
				t.Fatalf("defaultModelProfile(%v) = %q, want %q", tt.env, got, tt.want)
			}
		})
	}
}
