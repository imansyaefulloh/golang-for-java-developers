package handlers

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"slices"

	"example.com/pigura/internal/email"
	"example.com/pigura/internal/models"
)

// fakeUser is a user of the tests. Its password isn't hashed, because it isn't a secret.
type fakeUser struct {
	models.User
	password string
}

// fakeUsers keeps users in memory. With err, nothing works.
type fakeUsers struct {
	all []fakeUser
	err error
}

func (u *fakeUsers) Create(_ context.Context, email, password string) (models.User, error) {
	if u.err != nil {
		return models.User{}, u.err
	}
	for _, user := range u.all {
		if user.Email == email {
			return models.User{}, models.ErrEmailTaken
		}
	}
	user := models.User{ID: int64(len(u.all) + 1), Email: email}
	u.all = append(u.all, fakeUser{user, password})
	return user, nil
}

func (u *fakeUsers) Authenticate(_ context.Context, email, password string) (models.User, error) {
	if u.err != nil {
		return models.User{}, u.err
	}
	for _, user := range u.all {
		if user.Email == email && user.password == password {
			return user.User, nil
		}
	}
	return models.User{}, models.ErrWrongLogin
}

// fakeSessions keeps sessions in memory. With err, nothing works.
type fakeSessions struct {
	users  *fakeUsers
	tokens map[string]int64
	err    error
}

func (s *fakeSessions) Create(_ context.Context, userID int64) (string, error) {
	token := fmt.Sprintf("token-%d", len(s.tokens)+1)
	if s.err == nil {
		s.tokens[token] = userID
	}
	return token, s.err
}

func (s *fakeSessions) User(_ context.Context, token string) (models.User, error) {
	if s.err != nil {
		return models.User{}, s.err
	}
	for _, user := range s.users.all {
		if user.ID == s.tokens[token] {
			return user.User, nil
		}
	}
	return models.User{}, models.ErrNotFound
}

func (s *fakeSessions) Delete(_ context.Context, token string) error {
	delete(s.tokens, token)
	return s.err
}

func (s *fakeSessions) DeleteAll(_ context.Context, userID int64) error {
	maps.DeleteFunc(s.tokens, func(_ string, id int64) bool { return id == userID })
	return s.err
}

// fakeResets has tokens for the users. With err, nothing works.
type fakeResets struct {
	users *fakeUsers
	err   error
}

func (s *fakeResets) Create(_ context.Context, email string) (string, error) {
	for _, user := range s.users.all {
		if user.Email == email {
			return "reset+" + email, s.err
		}
	}
	return "", models.ErrNotFound
}

func (s *fakeResets) ChangePassword(_ context.Context, token, password string) error {
	for i, user := range s.users.all {
		if token == "reset+"+user.Email && s.err == nil {
			s.users.all[i].password = password
			return nil
		}
	}
	return cmp.Or(s.err, models.ErrNotFound)
}

// fakeConnections keeps connections of one service in memory. With err, nothing works.
type fakeConnections struct {
	users map[string]int64 // by the number at the service
	names map[int64]string
	err   error
}

func (c *fakeConnections) Save(_ context.Context, userID int64, _, accountID, name string) error {
	if owner, ok := c.users[accountID]; ok && owner != userID {
		return models.ErrConnected
	}
	if c.err == nil {
		c.users[accountID], c.names[userID] = userID, name
	}
	return c.err
}

func (c *fakeConnections) User(_ context.Context, _, accountID string) (models.User, error) {
	if id, ok := c.users[accountID]; ok && c.err == nil {
		return models.User{ID: id}, nil
	}
	return models.User{}, cmp.Or(c.err, models.ErrNotFound)
}

func (c *fakeConnections) Name(_ context.Context, userID int64, _ string) (string, error) {
	return c.names[userID], c.err
}

func (c *fakeConnections) Delete(_ context.Context, userID int64, _ string) error {
	maps.DeleteFunc(c.users, func(_ string, id int64) bool { return id == userID })
	delete(c.names, userID)
	return c.err
}

// fakeMailer keeps the emails. With err, nothing works.
type fakeMailer struct {
	sent []email.Message
	err  error
}

func (m *fakeMailer) Send(_ context.Context, message email.Message) error {
	m.sent = append(m.sent, message)
	return m.err
}

// fakeGalleries keeps galleries in memory. With err, nothing works.
type fakeGalleries struct {
	all []models.Gallery
	err error
}

func (s *fakeGalleries) Create(_ context.Context, userID int64, title string) (models.Gallery, error) {
	g := models.Gallery{ID: int64(len(s.all) + 1), UserID: userID, Title: title}
	if s.err == nil {
		s.all = append(s.all, g)
	}
	return g, s.err
}

func (s *fakeGalleries) Find(_ context.Context, id int64) (models.Gallery, error) {
	for _, g := range s.all {
		if g.ID == id && s.err == nil {
			return g, nil
		}
	}
	return models.Gallery{}, cmp.Or(s.err, models.ErrNotFound)
}

func (s *fakeGalleries) Update(_ context.Context, changed models.Gallery) error {
	for i, g := range s.all {
		if g.ID == changed.ID && s.err == nil {
			s.all[i] = changed
			return nil
		}
	}
	return cmp.Or(s.err, models.ErrNotFound)
}

func (s *fakeGalleries) ByUser(_ context.Context, userID int64) ([]models.Gallery, error) {
	return s.filter(func(g models.Gallery) bool { return g.UserID == userID })
}

func (s *fakeGalleries) Published(_ context.Context, _ int) ([]models.Gallery, error) {
	return s.filter(func(g models.Gallery) bool { return g.Published })
}

func (s *fakeGalleries) filter(keep func(models.Gallery) bool) ([]models.Gallery, error) {
	var found []models.Gallery
	for _, g := range s.all {
		if keep(g) {
			found = append(found, g)
		}
	}
	return found, s.err
}

func (s *fakeGalleries) Delete(_ context.Context, id int64) error {
	if s.err == nil {
		s.all = slices.DeleteFunc(s.all, func(g models.Gallery) bool { return g.ID == id })
	}
	return s.err
}
