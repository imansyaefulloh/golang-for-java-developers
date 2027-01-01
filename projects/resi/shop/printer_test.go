package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestMain lets the program with the tests play the printer, if a test asks for it.
func TestMain(m *testing.M) {
	switch role := os.Getenv("SHOP_TEST_PRINTER"); role {
	case "":
		m.Run()
	case "no paper":
		fmt.Fprintln(os.Stderr, "there is no paper")
		os.Exit(1)
	case "stuck":
		time.Sleep(time.Hour)
	default: // the path of a file, which takes the place of the paper
		text, err := io.ReadAll(os.Stdin)
		if err == nil {
			err = os.WriteFile(role, text, 0o600)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}

// testPrinter returns the path of a program that plays a role of TestMain.
func testPrinter(t *testing.T, role string) string {
	t.Helper()
	t.Setenv("SHOP_TEST_PRINTER", role) // The new process gets it, too.
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return program
}

func TestPrint(t *testing.T) {
	paper := filepath.Join(t.TempDir(), "paper.txt")
	if err := printWith(testPrinter(t, paper))(t.Context(), "RSI123456782\nSari Dewi\n"); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(paper)
	if want := "RSI123456782\nSari Dewi\n"; err != nil || string(got) != want {
		t.Errorf("the printer got %q, error %v, want %q", got, err, want)
	}
}

func TestPrintWithoutPaper(t *testing.T) {
	err := printWith(testPrinter(t, "no paper"))(t.Context(), "label")
	if err == nil || !strings.Contains(err.Error(), "there is no paper") {
		t.Errorf("error %v, want what the printer said", err)
	}
}

func TestPrinterIsMissing(t *testing.T) {
	if err := printWith("no-such-printer")(t.Context(), "label"); err == nil {
		t.Error("no error, although there is no such program")
	}
}

func TestPrinterIsStuck(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	if err := printWith(testPrinter(t, "stuck"))(ctx, "label"); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("error %v, want %v", err, context.DeadlineExceeded)
	}
}

func TestPrintLabelPage(t *testing.T) {
	t.Parallel()
	a, _ := newApp()
	p := newShipment(func(p *shipment) { p.Express = true })
	if err := a.store.Add(t.Context(), p); err != nil {
		t.Fatal(err)
	}
	var printed string
	a.print = func(_ context.Context, text string) error {
		printed = text
		return nil
	}
	w := a.visit("POST", "/parcels/"+p.Number+"/print", "")
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "is printed") {
		t.Errorf("status %d, want %d:\n%s", w.Code, http.StatusOK, w.Body)
	}
	for _, want := range []string{p.Number, "EXPRESS", "Toko Melati", "Sari Dewi", "Yogyakarta", "1.2 kg"} {
		if !strings.Contains(printed, want) {
			t.Errorf("the label doesn't contain %q:\n%s", want, printed)
		}
	}

	a.print = func(context.Context, string) error { return errors.New("there is no paper") }
	w = a.visit("POST", "/parcels/"+p.Number+"/print", "")
	if w.Code != http.StatusBadGateway || strings.Contains(w.Body.String(), "is printed") {
		t.Errorf("without paper: status %d, want %d:\n%s", w.Code, http.StatusBadGateway, w.Body)
	}
}
