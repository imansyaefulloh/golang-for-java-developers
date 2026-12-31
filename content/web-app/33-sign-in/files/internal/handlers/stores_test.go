package handlers

import (
	"context"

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
