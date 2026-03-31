package main

import (
	"database/sql"
	"fmt"
	"local/kareem/blogAggregator/internal/config"
	"local/kareem/blogAggregator/internal/database"
	"log"
	"os"

	_ "github.com/lib/pq"
)

type state struct {
	db  *database.Queries
	cfg *config.Config
}

func main() {

	cfg, err := config.Read()
	if err != nil {
		log.Fatalf("something went wrong! error: %v\n", err)
	}

	db, err := sql.Open("postgres", cfg.DbURL)
	if err != nil {
		log.Printf("something went wrong! error: %v\n", err)
		return
	}
	defer db.Close()
	dbQueries := database.New(db)
	s := &state{db: dbQueries, cfg: &cfg}

	cmds := commands{
		handlers: make(map[string]func(*state, command) error),
	}

	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerGetUsers)
	cmds.register("agg", handlerAgg)
	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("feeds", middlewareLoggedIn(handlerGetFeeds))
	cmds.register("follow", middlewareLoggedIn(handlerFollow))
	cmds.register("following", middlewareLoggedIn(handlerGetFeedFollowForUser))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))

	args := os.Args
	if len(args) < 2 {
		fmt.Println("not enough arguments")
	}
	cmd := command{
		name: args[1],
		args: args[2:],
	}
	err = cmds.run(s, cmd)
	if err != nil {
		log.Fatal(err)
	}
}
