package main

import "fmt"

type Device struct {
	Name  string
	hours int
}

func (d *Device) Use(hours int) {
	d.hours += hours
}

func (d *Device) Status() string {
	return fmt.Sprintf("%s, used %d hours", d.Name, d.hours)
}

// CoffeeMachine has everything that a Device has, and more.
type CoffeeMachine struct {
	Device // embedded: no field name
	cups   int
}

func (m *CoffeeMachine) Brew() {
	m.cups++
	m.Use(1)
}

func (m *CoffeeMachine) Status() string {
	basics := m.Device.Status()
	return fmt.Sprintf("%s, %d cups", basics, m.cups)
}

func main() {
	machine := CoffeeMachine{Device: Device{Name: "Barista"}}
	machine.Brew()
	machine.Brew()
	machine.Use(3)

	fmt.Println(machine.Name)
	fmt.Println(machine.Status())
}
