package main

import "fmt"

type Contact struct {
	name   string
	phones []string // nil until the first one is added
}

// FirstPhone also works if there is no contact.
func (c *Contact) FirstPhone() string {
	if c == nil || len(c.phones) == 0 {
		return "no number"
	}
	return c.phones[0]
}

func main() {
	dewi := &Contact{name: "Dewi"}
	budi := &Contact{name: "Budi"}
	budi.phones = append(budi.phones, "555-0101")

	book := map[string]*Contact{"Dewi": dewi, "Budi": budi}
	for _, name := range []string{"Budi", "Dewi", "Rani"} {
		fmt.Println(name, "has", book[name].FirstPhone())
	}

	for _, phone := range dewi.phones { // no check for nil
		fmt.Println("Never printed:", phone)
	}
	fmt.Println("Numbers:", len(dewi.phones))

	var old map[string]*Contact // nil, but can be read
	fmt.Println("In the old book:", len(old))
}
