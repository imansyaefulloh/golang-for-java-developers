package handlers

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestNoticeAppearsOnce(t *testing.T) {
	app := newApp()
	signedUp := post(app, "/sign-up", url.Values{"email": {"dewi@mail.example"}, "password": {"correct horse"}})
	first := open(app, "/account", signedUp)
	if !strings.Contains(first.Body.String(), `<p role="status"`) || !strings.Contains(first.Body.String(), "Welcome to Pigura!") {
		t.Errorf("no notice: %s", first.Body)
	}
	cookies := first.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != "notice" || cookies[0].MaxAge >= 0 {
		t.Errorf("the notice isn't deleted: %v", cookies)
	}
}

func TestNoticesAfterChanges(t *testing.T) {
	app := newApp(dewi)
	signedIn := post(app, "/sign-in", url.Values{"email": {"dewi@mail.example"}, "password": {"correct horse"}})
	answers := map[string]*httptest.ResponseRecorder{
		"You are signed out on all devices.":                  postAs(app, "/account/sign-out-everywhere", signedIn),
		"You are signed out.":                                 postAs(app, "/sign-out", signedIn),
		"Your password is changed. Sign in with the new one.": post(app, "/reset-password", url.Values{"token": {"reset+dewi@mail.example"}, "password": {"battery staple"}}),
	}
	for want, answer := range answers {
		if body := open(app, answer.Header().Get("Location"), answer).Body.String(); !strings.Contains(body, want) {
			t.Errorf("no %q in %q", want, body)
		}
	}
}

func TestVisitorsCannotInventNotices(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("Cookie", "notice=Call 0800 123")
	w := httptest.NewRecorder()
	newApp().Routes().ServeHTTP(w, r)
	if body := w.Body.String(); w.Code != http.StatusOK || strings.Contains(body, "0800") || strings.Contains(body, `role="status"`) {
		t.Errorf("got %d %q", w.Code, body)
	}
}
