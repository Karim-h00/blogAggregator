package main

import (
	"context"
	"fmt"
)

func handlerReset(s *state, cmd command) error {
	err := s.db.DeleteUser(context.Background())
	if err != nil {
		return fmt.Errorf("couldnt delete users. error: %w", err)
	}
	fmt.Println("users deleted successfully!")
	return nil
}
