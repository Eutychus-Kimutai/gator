package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"

	"github.com/Eutychus-Kimutai/gator/internal"
	"github.com/Eutychus-Kimutai/gator/internal/database"
	_ "github.com/lib/pq"
)

func main() {
	initialState := &state{&database.Queries{}, internal.ReadConfig()}

	if len(initialState.cfg.DbUrl) == 0 {
		fmt.Println("Error: db_url is empty")
	}
	dbURL := initialState.cfg.DbUrl
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		fmt.Printf("error connecting to db: %v", err)
	}

	dbQueries := database.New(db)
	initialState.db = dbQueries
	cmds := commands{
		Cmd: make(map[string]func(*state, command) error),
	}
	cmds.register("login", handerLogin)
	cmds.register("register", handleRegister)
	cmds.register("reset", reset)
	cmds.register("users", getUsers)
	cmds.register("agg", aggFunc)
	cmds.register("feeds", getDBFeeds)
	cmds.register("browse", browseFeed)
	cmds.register("addfeed", middlewareLoggedIn(addFeed))
	cmds.register("follow", middlewareLoggedIn(followFunc))
	cmds.register("following", middlewareLoggedIn(followingFunc))
	cmds.register("unfollow", middlewareLoggedIn(unfollowFunc))

	osArgs := command{
		Args: os.Args,
	}
	if len(osArgs.Args) > 1 {
		err := cmds.run(initialState, command{Name: osArgs.Args[1], Args: osArgs.Args})
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
	} else {
		fmt.Println("error, must provide at least two arguments")
		os.Exit(1)
	}
	data, _ := json.Marshal(initialState.cfg)
	path, err := internal.GetConfigFilePath()
	if err != nil {
		fmt.Printf("error getting path at main: %v", err)
	}
	os.WriteFile(path, data, 0644)
	os.Exit(0)
}
