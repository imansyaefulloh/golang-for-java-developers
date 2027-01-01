package handlers

// App has everything that the handlers need.
type App struct {
	DB    Database
	Users UserStore
}

// UserStore keeps the users.
type UserStore interface {
	Add(email string) error
	Count() int
}
