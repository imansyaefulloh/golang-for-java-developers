// Package web answers the app's HTTP requests.
package web

import (
	"encoding/json/v2"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"example.com/url-shortener/internal/link"
)

const maxAttempts = 5

type handler struct {
	store   link.Store
	baseURL string
	newCode func() string
}

// NewHandler returns the routes of the app. Short URLs start with baseURL.
func NewHandler(store link.Store, baseURL string) http.Handler {
	return routes(&handler{store: store, baseURL: baseURL, newCode: link.NewCode})
}

func routes(h *handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/links", h.create)
	mux.HandleFunc("GET /api/links/{code}", h.show)
	mux.HandleFunc("GET /{code}", h.follow)
	return mux
}

type createRequest struct {
	URL string `json:"url"`
}

type createResponse struct {
	Code     string `json:"code"`
	ShortURL string `json:"shortUrl"`
	URL      string `json:"url"`
}

func (h *handler) create(w http.ResponseWriter, r *http.Request) {
	var request createRequest
	err := json.UnmarshalRead(r.Body, &request)
	if err != nil {
		http.Error(w, "the request must be JSON", http.StatusBadRequest)
		return
	}

	l, err := h.add(r, request.URL)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	shortURL := h.baseURL + "/" + l.Code
	w.Header().Set("Location", shortURL)
	writeJSON(w, http.StatusCreated, createResponse{Code: l.Code, ShortURL: shortURL, URL: l.URL})
}

// add saves the URL with a new code, and tries another one if the code is taken.
func (h *handler) add(r *http.Request, url string) (link.Link, error) {
	var l link.Link
	var err error
	for range maxAttempts {
		l, err = h.store.Add(r.Context(), h.newCode(), url)
		if !errors.Is(err, link.ErrCodeTaken) {
			break
		}
	}
	return l, err
}

func (h *handler) follow(w http.ResponseWriter, r *http.Request) {
	l, err := h.store.Visit(r.Context(), r.PathValue("code"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	http.Redirect(w, r, l.URL, http.StatusFound)
}

type showResponse struct {
	Code      string    `json:"code"`
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"createdAt"`
	Visits    int64     `json:"visits"`
}

func (h *handler) show(w http.ResponseWriter, r *http.Request) {
	l, err := h.store.Get(r.Context(), r.PathValue("code"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, showResponse(l))
}

// fail answers with the error's status. Unexpected errors go to the log, and
// the client only learns that something went wrong.
func (h *handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, link.ErrNotFound) {
		http.Error(w, "there is no such link", http.StatusNotFound)
		return
	}
	slog.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "error", err)
	http.Error(w, "something went wrong", http.StatusInternalServerError)
}
