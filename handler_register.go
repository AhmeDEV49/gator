package main

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/ahmedev49/blog-aggregator/internal/database"
	uuid "github.com/google/uuid"
	"os"
	"time"
)

func handlerRegister(s *state, cmd command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %s <name>", cmd.Name)
	}

	uuidGenerated := uuid.New()

	name := sql.NullString{String: cmd.Args[0], Valid: true}

	params := database.CreateUserParams{
		ID:        uuidGenerated,
		CreatedAt: sql.NullTime{Time: time.Now(), Valid: true},
		UpdatedAt: sql.NullTime{Time: time.Now(), Valid: true},
		Name:      name,
	}

	user, err := s.db.FindUser(context.Background(), name)

	if err == nil {
		fmt.Print("err occurred ", err)
		os.Exit(1)
	}

	user, err = s.db.CreateUser(context.Background(), params)

	if err != nil {
		return err
	}

	err = s.cfg.SetUser(user.Name.String)

	if err != nil {
		return err
	}

	fmt.Println("User was created :")
	fmt.Println(user.ID)
	fmt.Println(user.Name)
	fmt.Println(user.CreatedAt)
	fmt.Println(user.UpdatedAt)

	return nil
}
