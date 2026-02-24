package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/Eutychus-Kimutai/gator/internal/database"
)

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(s *state, cmd command) error {
	f := func(s *state, cmd command) error {
		if len(s.cfg.Current_user_name) == 0 {
			return errors.New("not logged in")
		}
		userStruct, err := s.db.GetUser(context.Background(), sql.NullString{String: s.cfg.Current_user_name, Valid: true})
		if err != nil {
			return fmt.Errorf("user not found: %w", err)
		}
		if err := handler(s, cmd, userStruct); err != nil {
			return err
		}
		return nil
	}
	return f
}
