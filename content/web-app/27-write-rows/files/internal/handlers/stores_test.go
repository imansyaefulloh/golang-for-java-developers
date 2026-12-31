package handlers

import "context"

// fakeUsers keeps users in memory. With err, nothing works.
type fakeUsers struct {
	emails []string
	err    error
}

func (u *fakeUsers) Add(_ context.Context, email string) error {
	if u.err == nil {
		u.emails = append(u.emails, email)
	}
	return u.err
}

func (u *fakeUsers) Count(context.Context) (int, error) { return len(u.emails), u.err }
