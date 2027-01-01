package handlers

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"
)

// Database can say whether it is there.
type Database interface {
	Ping(ctx context.Context) error
}

// showHealth tells other programs whether the app can work.
func (a App) showHealth(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := a.DB.Ping(ctx); err != nil {
		log.Print(err)
		http.Error(w, "no database", http.StatusServiceUnavailable)
		return
	}
	fmt.Fprintln(w, "ok")
}
