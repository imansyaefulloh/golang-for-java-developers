package main

import (
	"encoding/json/v2"
	"fmt"
)

type Item struct {
	Name  string `json:"name"`
	Price int    `json:"price"`
}

type Order struct {
	Customer string `json:"customer"`
	Items    []Item `json:"items"`
}

type Receipt struct {
	Customer string `json:"customer"`
	Total    int    `json:"total"`
	Note     string `json:"note,omitzero"`
}

const input = `{"customer": "Rani", "items": [
	{"name": "tea", "price": 4},
	{"name": "rice", "price": 7}
]}`

func main() {
	var order Order
	err := json.Unmarshal([]byte(input), &order)
	if err != nil {
		fmt.Println("Can't read the order:", err)
		return
	}

	receipt := Receipt{Customer: order.Customer}
	for _, item := range order.Items {
		fmt.Println(item.Name, "costs", item.Price)
		receipt.Total += item.Price
	}

	output, err := json.Marshal(receipt)
	if err != nil {
		fmt.Println("Can't write the receipt:", err)
		return
	}
	fmt.Println(string(output))
}
