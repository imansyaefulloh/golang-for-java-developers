// Package config reads the settings of a program.
package config

import (
	"cmp"
	"fmt"
	"strconv"
	"strings"
)

// Config has the settings of a shop.
type Config struct {
	Address  string // from ADDR, or 127.0.0.1:4000 if it is empty
	Password string // from SHOP_PASSWORD, which is needed
	MaxGrams int    // from MAX_GRAMS, or 30000 if it is empty
}

// Load reads the settings with a function such as os.Getenv, and uses nothing else.
//
// MAX_GRAMS must be a whole number above 0. If settings are missing or wrong, the
// error names all of these variables. It never contains a value, because errors
// end in logs, and values can be secret.
func Load(getenv func(string) string) (Config, error) {
	var wrong []string
	password := getenv("SHOP_PASSWORD")
	if password == "" {
		wrong = append(wrong, "SHOP_PASSWORD")
	}
	grams, err := strconv.ParseInt(cmp.Or(getenv("MAX_GRAMS"), "30000"), 10, 0)
	if err != nil || grams < 1 {
		wrong = append(wrong, "MAX_GRAMS")
	}
	if len(wrong) > 0 {
		return Config{}, fmt.Errorf("wrong settings: %s", strings.Join(wrong, ", "))
	}
	return Config{cmp.Or(getenv("ADDR"), "127.0.0.1:4000"), password, int(grams)}, nil
}
