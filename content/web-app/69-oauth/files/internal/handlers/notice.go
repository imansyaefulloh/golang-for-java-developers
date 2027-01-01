package handlers

import (
	"net/http"
	"time"
)

const noticeCookie = "notice"

// notices are all messages that the next page can show.
var notices = map[string]string{
	"welcome":               "Welcome to Pigura!",
	"signed-out":            "You are signed out.",
	"signed-out-everywhere": "You are signed out on all devices.",
	"gallery-created":       "Your gallery is ready.",
	"gallery-saved":         "Your changes are saved.",
	"gallery-deleted":       "Your gallery is deleted.",
	"connected":             "Your account is connected.",
	"disconnected":          "Your account is no longer connected.",
	"not-connected":         "No account was connected.",
	"photo-deleted":         "The photo is deleted.",
	"photos-saved":          "Your photos are saved.",
	"password-changed":      "Your password is changed. Sign in with the new one.",
}

// notify lets the next page show a message.
func (a App) notify(w http.ResponseWriter, name string) {
	a.setCookie(w, noticeCookie, name, time.Minute)
}

// takeNotice returns the message for this page, and deletes it, so that it appears only once.
func takeNotice(w http.ResponseWriter, r *http.Request) string {
	cookie, err := r.Cookie(noticeCookie)
	if err != nil {
		return ""
	}
	http.SetCookie(w, &http.Cookie{Name: noticeCookie, Path: "/", MaxAge: -1})
	w.Header().Set("Cache-Control", "no-store")
	return notices[cookie.Value]
}
