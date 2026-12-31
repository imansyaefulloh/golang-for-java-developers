package handlers

import (
	"fmt"
	"net/http"
)

// sameOrigin refuses forms that come from other sites.
func sameOrigin(next http.Handler) http.Handler {
	protection := http.NewCrossOriginProtection()
	protection.SetDenyHandler(handle(func(w http.ResponseWriter, r *http.Request) error {
		cause := fmt.Errorf("%s %q from %q", r.Method, r.URL.Path, r.Header.Get("Origin"))
		return &visitorError{http.StatusForbidden, "This form comes from another site.", cause}
	}))
	return protection.Handler(next)
}
