package parcel

import "testing"

func TestValid(t *testing.T) {
	if !Valid("RSI123456782") {
		t.Error("a correct number should be valid")
	}
}

func TestValidRefuses(t *testing.T) {
	if Valid("ABC123456782") {
		t.Error("a number needs RSI at the start")
	}
	if Valid("RSI1234") {
		t.Error("a number needs nine digits")
	}
	if Valid("RSI12345678x") {
		t.Error("a letter isn't a digit")
	}
}
