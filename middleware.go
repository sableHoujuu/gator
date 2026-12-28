package main

import (
	"context"

	"github.com/sableHoujuu/blogAggregator/internal/database"
)

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	// Takes a handler that requires a user, and uses the logged-in user to invoke it when the returned function is called
	return func(s *state, cmd command) error {

		user, err := s.db.GetUser(context.Background(), s.cfgPtr.CurrentUserName)
		if err != nil {
			return err
		}

		err = handler(s, cmd, user)
		if err != nil {
			return err
		}

		return nil
	}
}
