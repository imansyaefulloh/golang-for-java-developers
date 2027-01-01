package handlers

import (
	"log"
	"net/http"
)

// sameOrigin refuses forms that come from other sites.
func sameOrigin(next http.Handler) http.Handler {
	protection := http.NewCrossOriginProtection()
	protection.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("refused %s %q from %q", r.Method, r.URL.Path, r.Header.Get("Origin"))
		http.Error(w, "This form comes from another site.", http.StatusForbidden)
	}))
	return protection.Handler(next)
}
