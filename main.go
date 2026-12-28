package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/sableHoujuu/blogAggregator/internal/config"
	"github.com/sableHoujuu/blogAggregator/internal/database"

	_ "github.com/lib/pq"
)

type state struct {
	cfgPtr *config.Config
	db     *database.Queries
}

func main() {
	programState := state{
		cfgPtr: config.Read(),
	}

	cmds := commands{
		cmdMap: make(map[string]func(*state, command) error),
	}

	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerGetUsers)
	cmds.register("agg", handlerAgg)
	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("feeds", handlerListFeeds)
	cmds.register("follow", middlewareLoggedIn(handlerFollowFeed))
	cmds.register("following", middlewareLoggedIn(handlerFollowing))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	cmds.register("browse", middlewareLoggedIn(handlerBrowse))

	args := os.Args
	if len(args) < 2 {
		fmt.Println("Please enter a command.")
		os.Exit(1)
	}

	dbURL := config.Read().DbUrl
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		fmt.Println(err)
	}
	programState.db = database.New(db)

	cmd := command{
		name: args[1],
		args: args[2:],
	}
	err = cmds.run(&programState, cmd)
	if err != nil {
		log.Fatal(err)
	}
}
