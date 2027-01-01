package parcel_test

import (
	"fmt"

	"example.com/resi/parcel"
)

func ExampleParse() {
	number, err := parcel.Parse("rsi 1234 5678 2")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(number)
	// Output: RSI123456782
}

func ExampleParse_typo() {
	_, err := parcel.Parse("RSI123456783")
	fmt.Println(err)
	// Output: the check digit is wrong
}

func ExamplePrice() {
	for _, grams := range []int{800, 1000, 1200} {
		fmt.Printf("%d g cost %d\n", grams, parcel.Price(grams))
	}
	// Output:
	// 800 g cost 5
	// 1000 g cost 5
	// 1200 g cost 10
}
