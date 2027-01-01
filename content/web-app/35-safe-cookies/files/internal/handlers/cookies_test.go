package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCookiesAreHardToSteal(t *testing.T) {
	for _, secure := range []bool{false, true} {
		w := httptest.NewRecorder()
		App{SecureCookies: secure}.setCookie(w, "user", "dewi@mail.example")
		c := w.Result().Cookies()[0]
		if !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.Path != "/" || c.Secure != secure {
			t.Errorf("with SecureCookies %t: %s", secure, c)
		}
	}
}
