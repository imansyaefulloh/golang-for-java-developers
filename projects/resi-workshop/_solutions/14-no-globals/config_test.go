package config

import (
	"strings"
	"testing"
)

// load calls Load with these settings, and no others.
func load(settings map[string]string) (Config, error) {
	return Load(func(name string) string { return settings[name] })
}

func TestLoad(t *testing.T) {
	got, err := load(map[string]string{"SHOP_PASSWORD": "secret"})
	if want := (Config{"127.0.0.1:4000", "secret", 30_000}); err != nil || got != want {
		t.Errorf("only the password: %+v, error %v, want %+v", got, err, want)
	}
	got, err = load(map[string]string{"ADDR": "0.0.0.0:80", "SHOP_PASSWORD": "secret", "MAX_GRAMS": "1"})
	if want := (Config{"0.0.0.0:80", "secret", 1}); err != nil || got != want {
		t.Errorf("all settings: %+v, error %v, want %+v", got, err, want)
	}
}

func TestLoadRefuses(t *testing.T) {
	const good = "a-long-password"
	for name, test := range map[string]struct {
		password, grams string
		want, not       []string
	}{
		"nothing":      {"", "", []string{"SHOP_PASSWORD"}, []string{"MAX_GRAMS"}},
		"zero":         {good, "0", []string{"MAX_GRAMS"}, []string{"SHOP_PASSWORD", good}},
		"negative":     {good, "-5", []string{"MAX_GRAMS"}, nil},
		"not a number": {good, "my-secret", []string{"MAX_GRAMS"}, []string{"my-secret", good}},
		"both":         {"", "many", []string{"SHOP_PASSWORD", "MAX_GRAMS"}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := load(map[string]string{"SHOP_PASSWORD": test.password, "MAX_GRAMS": test.grams})
			if err == nil {
				t.Fatal("no error")
			}
			for _, want := range test.want {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("the error doesn't name %s: %v", want, err)
				}
			}
			for _, not := range test.not {
				if strings.Contains(err.Error(), not) {
					t.Errorf("the error contains %q: %v", not, err)
				}
			}
		})
	}
}
