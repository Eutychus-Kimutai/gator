package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/Eutychus-Kimutai/gator/internal/database"
	"github.com/google/uuid"
)

func handerLogin(s *state, cmd command) error {
	if len(cmd.Args) == 2 {
		return errors.New("username required")
	}
	name := cmd.Args[2]
	userName := sql.NullString{String: name, Valid: true}
	user, err := s.db.GetUser(context.Background(), userName)
	if err != nil {
		return errors.New("user does not exist, register user and login again")
	}
	s.cfg.SetUser(user.UserName.String)
	fmt.Printf("the user %v, has been set successfully\n", cmd.Args[2])
	return nil
}

func handleRegister(s *state, cmd command) error {
	if len(cmd.Args) == 2 {
		return errors.New("name required for registration")
	}
	var UserID = uuid.New()
	if len(cmd.Args) > 2 {
		name := sql.NullString{String: cmd.Args[2], Valid: true}

		user, err := s.db.CreateUser(context.Background(), database.CreateUserParams{
			ID:        UserID,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			UserName:  name,
		})
		if err != nil {
			return fmt.Errorf("error creating user: %w", err)
		}
		fmt.Printf("the user %v, has been registered successfully\n", cmd.Args[2])
		s.cfg.SetUser(user.UserName.String)

	}
	return nil
}

func reset(s *state, cmd command) error {
	if len(cmd.Args) > 1 {
		err := s.db.Reset(context.Background())
		if err != nil {
			return fmt.Errorf("error resetting db: %w", err)
		}
		fmt.Println("DB reset successful!")
	}
	return nil
}

func getUsers(s *state, cmd command) error {
	if len(cmd.Args) > 1 {
		usersSlice, err := s.db.GetUsers(context.Background())
		if err != nil {
			return fmt.Errorf("error getting users: %w", err)
		}

		for i := 0; i < len(usersSlice); i++ {
			user := sql.NullString{String: usersSlice[i].String, Valid: true}
			if user.String == s.cfg.Current_user_name {
				fmt.Printf("* %v (current)\n", user.String)
			} else {
				fmt.Printf("* %v\n", user.String)
			}
		}
		if len(usersSlice) == 0 {
			fmt.Println("No users found")
		}
	}
	return nil
}
