package main

import _ "github.com/lib/pq"
import (
	"fmt"
	"github.com/arey-dev/gator/internal/config"
	"github.com/arey-dev/gator/internal/database"
	"os"
	"database/sql"
)

type State struct {
	db *database.Queries
	config *config.Config
}


func main() {
	cfg := config.Read()

	db, err := sql.Open("postgres", cfg.DbUrl)
	
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	defer db.Close()

	dbQueries := database.New(db)

	state := State{
		db: dbQueries,
		config: &cfg,
	}

	commands := Commands{
		Items: make(map[string]func(*State, Command) error),
	}

	commands.register("login", handlerLogin)
	commands.register("register", handlerRegister)
	commands.register("reset", handlerReset)
	commands.register("users", handlerUsers)
	commands.register("agg", handlerAgg)
	commands.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	commands.register("feeds", handlerFeeds)
	commands.register("follow", middlewareLoggedIn(handlerFollow))
	commands.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	commands.register("following", middlewareLoggedIn(handlerFollowing))
	commands.register("browse", middlewareLoggedIn(handlerBrowse))

	if len(os.Args) < 2 {
		fmt.Println("not enough arguments")
		os.Exit(1)
	}

	command := Command{
		Name: os.Args[1],
		Args: os.Args[2:],
	}

	err = commands.run(&state, command)

	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}


