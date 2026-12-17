package main

import (
	"path/filepath"
	"testing"
)

func TestIgnore(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{".", false},
		{".gitignore", true},
		{".hidden", true},
		{"...", true},
		{".env.local", true},
		{"index.html", false},
		{"main.go", false},
		{"normal_file.go", false},
		{"file~", true},
		{"file~backup", true},
		{"backup~", true},
		{"~backup", true},
		{"normal~file.go", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ignore(tt.name)

			if got != tt.want {
				t.Errorf("ignore(%q) = %v, want %v",
					tt.name, got, tt.want)
			}
		})
	}
}

func TestPayloadReloads(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{"single CSS", false},
		{"multiple CSS", false},
		{"CSS and HTML", true},
		{"HTML and CSS", true},
		{"single JS", true},
		{"empty payload", true},
		{"multiple non-CSS", true},
		{"CSS map", true},
		{"mixed batch", true},
	}

	payloads := []string{
		"style.css",
		"style.css" + sep + "theme.css" + sep + "main.css",
		"style.css" + sep + "index.html",
		"index.html" + sep + "style.css",
		"script.js",
		"",
		"app.js" + sep + "main.go",
		"style.css.map",
		"style.css" + sep + "app.js" + sep + "theme.css",
	}

	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := payloadReloads(payloads[i])

			if got != tt.want {
				t.Errorf("payloadReloads(%q) = %v, want %v",
					payloads[i], got, tt.want)
			}
		})
	}
}

func TestPathToURL(t *testing.T) {
	tests := []struct {
		name       string
		staticPath string
		path       string
		want       string
	}{
		{
			name:       "root file",
			staticPath: "static",
			path:       filepath.Join("static", "index.html"),
			want:       "/index.html",
		},
		{
			name:       "nested file",
			staticPath: "static",
			path:       filepath.Join("static", "css", "style.css"),
			want:       "/css/style.css",
		},
		{
			name:       "different root",
			staticPath: "public",
			path:       filepath.Join("public", "js", "app.js"),
			want:       "/js/app.js",
		},
		{
			name:       "path with spaces",
			staticPath: "static",
			path:       filepath.Join("static", "my files", "index.html"),
			want:       "/my files/index.html",
		},
		{
			name:       "deeply nested file",
			staticPath: "static",
			path:       filepath.Join("static", "assets", "icons", "logo.svg"),
			want:       "/assets/icons/logo.svg",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := PathToURL(tt.staticPath, tt.path)

			if got != tt.want {
				t.Errorf("PathToURL(%q, %q) = %q, want %q",
					tt.staticPath, tt.path, got, tt.want)
			}
		})
	}
}
