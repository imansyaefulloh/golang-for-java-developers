package parcel

// checkDigit calculates the last digit of a tracking number
// from the others, with the Luhn algorithm.
func checkDigit(digits string) byte {
	sum := 0
	for i := range len(digits) {
		// From the right, every other digit counts double.
		digit := int(digits[len(digits)-1-i] - '0')
		if i%2 == 0 {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}
		sum += digit
	}
	return byte('0' + (10-sum%10)%10)
}
