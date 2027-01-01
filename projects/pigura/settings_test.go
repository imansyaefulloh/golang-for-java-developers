package main

import (
	"strings"
	"testing"
)

// environment returns a function like os.Getenv for these variables.
func environment(variables map[string]string) func(string) string {
	return func(name string) string { return variables[name] }
}

func TestSettingsOfYourComputer(t *testing.T) {
	s, err := readSettings(environment(nil))
	if err != nil {
		t.Fatal(err)
	}
	if s.Address != "localhost:4000" || s.BaseURL != "http://localhost:4000" || s.PhotosDir != "uploads" || s.secure() {
		t.Errorf("got %+v", s)
	}
}

func TestSettingsOfAServer(t *testing.T) {
	s, err := readSettings(environment(map[string]string{
		"ADDRESS":              ":4000",
		"BASE_URL":             "https://pigura.example/",
		"DATABASE_URL":         "postgres://db/pigura",
		"PHOTOS_DIR":           "/photos",
		"SMTP_SERVER":          "smtp.mail.example:587",
		"EMAIL_FROM":           "hello@pigura.example",
		"GITHUB_CLIENT_ID":     "id-1",
		"GITHUB_CLIENT_SECRET": "secret-1",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if s.Address != ":4000" || s.BaseURL != "https://pigura.example" || s.PhotosDir != "/photos" || !s.secure() || s.OAuth == nil || s.OAuth.Name != "GitHub" {
		t.Errorf("got %+v", s)
	}
}

func TestSettingsNameAllProblems(t *testing.T) {
	tests := []struct {
		name      string
		variables map[string]string
		want      []string
	}{
		{"a server without settings", map[string]string{"BASE_URL": "https://pigura.example"}, []string{"DATABASE_URL", "SMTP_SERVER"}},
		{"practice on a server", map[string]string{"BASE_URL": "https://pigura.example", "PRACTICE_PROVIDER": "http://localhost:4001"}, []string{"PRACTICE_PROVIDER"}},
		{"half of GitHub", map[string]string{"GITHUB_CLIENT_ID": "id-1"}, []string{"GITHUB_CLIENT_SECRET"}},
		{"no scheme", map[string]string{"BASE_URL": "pigura.example"}, []string{"BASE_URL"}},
		{"wrong scheme", map[string]string{"BASE_URL": "ftp://pigura.example"}, []string{"BASE_URL"}},
		{"two at once", map[string]string{"BASE_URL": "/", "SMTP_SERVER": "smtp.mail.example"}, []string{"BASE_URL", "SMTP_SERVER"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := readSettings(environment(tt.variables))
			if err == nil {
				t.Fatal("no error")
			}
			for _, name := range tt.want {
				if !strings.Contains(err.Error(), name) {
					t.Errorf("the error doesn't name %s: %v", name, err)
				}
			}
		})
	}
}
