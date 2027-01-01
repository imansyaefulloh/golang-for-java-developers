package handlers

import (
	"context"
	"errors"
	"net/http"

	"example.com/pigura/internal/models"
	"example.com/pigura/internal/views"
)

// userKey is the name of the user in a context. No other package can use the same one.
type userKey struct{}

// currentUser returns who sent the request, or nil if nobody is signed in.
func currentUser(r *http.Request) *models.User {
	user, _ := r.Context().Value(userKey{}).(*models.User)
	return user
}

// loadUser finds the user of the session, and puts it into the context.
func (a App) loadUser(next http.Handler) http.Handler {
	return handle(func(w http.ResponseWriter, r *http.Request) error {
		cookie, err := r.Cookie(sessionCookie)
		if err != nil {
			next.ServeHTTP(w, r) // There is no cookie.
			return nil
		}
		user, err := a.Sessions.User(r.Context(), cookie.Value)
		if errors.Is(err, models.ErrNotFound) {
			next.ServeHTTP(w, r)
			return nil
		}
		if err != nil {
			return err
		}
		w.Header().Set("Cache-Control", "no-store") // Every page now shows who is signed in.
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey{}, &user)))
		return nil
	})
}

// requireUser sends strangers to the form for signing in.
func requireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if currentUser(r) == nil {
			http.Redirect(w, r, "/sign-in", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// strangersOnly sends users to their account, because they are already signed in.
func strangersOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if currentUser(r) != nil {
			http.Redirect(w, r, "/account", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// render answers with a page that knows whether somebody is signed in, and what has just happened.
func render(w http.ResponseWriter, r *http.Request, status int, name string, data any) {
	views.Render(w, status, name, views.Page{
		SignedIn: currentUser(r) != nil,
		Notice:   takeNotice(w, r),
		Data:     data,
	})
}
