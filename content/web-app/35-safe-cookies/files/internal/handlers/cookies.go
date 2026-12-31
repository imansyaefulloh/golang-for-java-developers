package handlers

import "net/http"

// setCookie sends a cookie that scripts can't read, and that other sites can't make the browser send with a form.
func (a App) setCookie(w http.ResponseWriter, name, value string) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		HttpOnly: true,
		Secure:   a.SecureCookies,
		SameSite: http.SameSiteLaxMode,
	})
}
