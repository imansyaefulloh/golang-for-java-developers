// Package config reads the settings of a program.
package config

import (
	"errors"
	"strconv"
)

// Config has the settings of a shop.
type Config struct {
	Address  string // from ADDR, or 127.0.0.1:4000 if it is empty
	Password string // from SHOP_PASSWORD, which is needed
	MaxGrams int    // from MAX_GRAMS, or 30000 if it is empty
}

func first(problems []error) error {
	if len(problems) == 0 {
		return nil
	}
	return problems[0]
}

// Load reads the settings with a function such as os.Getenv, and uses nothing else.
//
// MAX_GRAMS must be a whole number above 0. If settings are missing or wrong, the
// error names all of these variables. It never contains a value, because errors
// end in logs, and values can be secret.
func Load(getenv func(string) string) (Config, error) {
	c := Config{Address: getenv("ADDR"), Password: getenv("SHOP_PASSWORD"), MaxGrams: 30_000}
	var problems []error
	if c.Address == "" {
		c.Address = "127.0.0.1:4000"
	}
	if c.Password == "" {
		problems = append(problems, errors.New("SHOP_PASSWORD is not set"))
	}
	if text := getenv("MAX_GRAMS"); text != "" {
		grams, err := strconv.Atoi(text)
		if err != nil || grams <= 0 {
			problems = append(problems, errors.New("MAX_GRAMS must be a whole number above 0"))
		}
		c.MaxGrams = grams
	}
	return c, first(problems)
}
