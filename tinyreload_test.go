package main

import "testing"

func TestIgnore(t *testing.T) {
    tests := []struct {
        name string
        want bool
    }{
        {".", false},
        {".gitignore", true},
        {".hidden", true},
        {"index.html", false},
        {"main.go", false},
        {"file~", true},
        {"file~backup", true},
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
        {"style.css", false},
        {"style.css" + sep + "theme.css", false},
        {"style.css" + sep + "index.html", true},
        {"index.html" + sep + "style.css", true},
        {"script.js", true},
        {"", true},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := payloadReloads(tt.name)

            if got != tt.want {
                t.Errorf("payloadReloads(%q) = %v, want %v",
                    tt.name, got, tt.want)
            }
        })
    }
}

func TestPathToURL(t *testing.T) {
    tests := []struct {
        staticPath string
        path       string
        want       string
    }{
        {
            staticPath: "static",
            path:       "static/index.html",
            want:       "/index.html",
        },
        {
            staticPath: "static",
            path:       "static/css/style.css",
            want:       "/css/style.css",
        },
        {
            staticPath: "public",
            path:       "public/js/app.js",
            want:       "/js/app.js",
        },
    }

    for _, tt := range tests {
        t.Run(tt.path, func(t *testing.T) {
            got := PathToURL(tt.staticPath, tt.path)

            if got != tt.want {
                t.Errorf("PathToURL(%q, %q) = %q, want %q",
                    tt.staticPath, tt.path, got, tt.want)
            }
        })
    }
}
