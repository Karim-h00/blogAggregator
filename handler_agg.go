package main

import (
	"context"
	"fmt"
)

func handlerAgg(s *state, cmd command) error {
	// if len(cmd.args) != 1 {
	// 	return fmt.Errorf("usage: %v <link>", cmd.name)
	// }
	ctx := context.Background()

	link := "https://www.wagslane.dev/index.xml"
	feed, err := fetchFeed(ctx, link)
	if err != nil {
		return fmt.Errorf("error getting feed: %w", err)
	}
	fmt.Printf("%+v\n", feed)

	return nil
}
