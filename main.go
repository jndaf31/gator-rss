package main

import (
	"database/sql"
	"log"
	"os"

	"github.com/jndaf31/gator-rss/internal/config"
	"github.com/jndaf31/gator-rss/internal/database"
)
import _ "github.com/lib/pq"

type state struct {
	configPtr *config.Config
	db        *database.Queries
}

func main() {
	c, err := config.Read()
	if err != nil {
		log.Fatal(err)
	}
	var s = &state{configPtr: &c}
	var cmdList = commands{commandsList: make(map[string]func(*state, command) error)}

	db, err := sql.Open("postgres", c.DbUrl)
	s.db = database.New(db)

	cmdList.register("login", handlerLogin)
	cmdList.register("register", handlerRegister)
	cmdList.register("reset", handlerReset)
	cmdList.register("users", handlerUsers)
	cmdList.register("agg", handlerAgg)
	cmdList.register("addfeed", handlerAddfeed)
	cmdList.register("feeds", handlerFeeds)
	cmdList.register("follow", handlerFollow)
	cmdList.register("following", handlerFollowing)

	input := os.Args
	if len(input) < 2 {
		log.Fatal("not enough arguments")
	}

	err = cmdList.run(s,
		command{
			name: input[1],
			args: input[2:]})
	if err != nil {
		log.Fatal(err)
	}
}
