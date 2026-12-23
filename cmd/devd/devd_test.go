package main

import "testing"

func TestBrowserURL(t *testing.T) {
	const base = "https://localhost:8443"
	for _, tt := range []struct {
		name string
		path string
		want string
	}{
		{name: "default", want: base},
		{name: "relative route", path: "dashboard/settings", want: base + "/dashboard/settings"},
		{name: "absolute path and URL components", path: "/demo%2Fpage?tab=one%20two#settings", want: base + "/demo%2Fpage?tab=one%20two#settings"},
		{name: "fragment at root", path: "#settings", want: base + "#settings"},
		{name: "absolute URL", path: "https://example.com/settings"},
		{name: "network path", path: "//example.com/settings"},
		{name: "invalid escape", path: "/settings%xx"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := browserURL(base, tt.path)
			if tt.want == "" {
				if err == nil {
					t.Fatalf("browserURL(%q) = %q, want error", tt.path, got)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Fatalf("browserURL(%q) = %q, %v, want %q", tt.path, got, err, tt.want)
			}
		})
	}
}
