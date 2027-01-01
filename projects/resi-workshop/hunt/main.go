// Hunt tries your tests on versions of the code with bugs, and says which bugs they find.
// Start it in the folder resi-workshop, with the number of a hunt:
//
//	go run ./hunt 2
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"time"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	if err := run(ctx, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "hunt:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	root, err := os.Getwd()
	if err != nil {
		return err
	}
	w := workshop{root: root, limit: 10 * time.Second}
	if len(args) == 1 {
		if number, err := strconv.Atoi(args[0]); err == nil {
			_, _, err := w.hunt(ctx, number, os.Stdout)
			return err
		}
	}
	names, err := w.names()
	if err != nil {
		return err
	}
	return fmt.Errorf("say which hunt, such as: go run ./hunt 1\nThere are: %s", strings.Join(names, ", "))
}
