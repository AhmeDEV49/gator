package main

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/ahmedev49/blog-aggregator/internal/database"
)

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		user, err := s.db.FindUser(context.Background(), sql.NullString{String: s.cfg.CurrentUserName, Valid: true})

		if err != nil {
			return fmt.Errorf("user was not found : %s", err)
		}

		return handler(s, cmd, user)
	}
}
