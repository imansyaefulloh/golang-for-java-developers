package shelf

import "testing"

func TestFind(t *testing.T) {
	// Different digits, so that swapping them would show.
	shelf, place, err := Find("RSI123456782")
	if err != nil {
		t.Fatalf("Find returned an error: %v", err)
	}
	if shelf != 8 || place != 2 {
		t.Errorf("Find = shelf %d, place %d, want shelf 8, place 2", shelf, place)
	}
}

func TestFindTooShort(t *testing.T) {
	if _, _, err := Find("7"); err == nil {
		t.Error(`Find("7") should return an error`)
	}
}

func TestFindLetters(t *testing.T) {
	if _, _, err := Find("RSI1x"); err == nil {
		t.Error(`Find("RSI1x") should return an error for the place`)
	}
	if _, _, err := Find("RSIx1"); err == nil {
		t.Error(`Find("RSIx1") should return an error for the shelf`)
	}
}
