package main

import "fmt"

type Celsius float64

func (c Celsius) Fahrenheit() float64 {
	return float64(c)*9/5 + 32
}

// Thermostat controls the heating of one room.
type Thermostat struct {
	room   string
	target Celsius
}

func (t *Thermostat) Warmer(by Celsius) {
	t.target += by
}

func (t *Thermostat) Show() {
	fmt.Printf("%s: %.1f °C or %.1f °F\n",
		t.room, t.target, t.target.Fahrenheit())
}

func main() {
	home := []Thermostat{
		{room: "Kitchen", target: 19},
		{room: "Bath", target: 22},
	}
	for i := range home {
		home[i].Warmer(1.5)
	}
	for i := range home {
		home[i].Show()
	}
}
