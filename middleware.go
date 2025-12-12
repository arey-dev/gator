package main

import (
	"context"
	"fmt"
	"github.com/arey-dev/gator/internal/database"
)

func middlewareLoggedIn(handler func(s *State, cmd Command, user database.User) error) func (*State, Command) error {
	return func (s *State, cmd Command) error {
		ctx := context.Background()

		user, err := s.db.GetUser(ctx, s.config.CurrentUserName)

		if err != nil {
			fmt.Printf("error: %v\n", err)
			return err
		}

		err = handler(s, cmd, user)

		if err != nil {
			fmt.Printf("error: %v\n", err)
			return err
		}

		return nil
	}
}
