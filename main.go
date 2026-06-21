package main

import (
	"log"

	"github.com/rifazlyev/go_final_project/config"
	"github.com/rifazlyev/go_final_project/pkg/api"
	"github.com/rifazlyev/go_final_project/pkg/db"
	"github.com/rifazlyev/go_final_project/pkg/server"
)

func main() {
	cfg, err := config.Load()

	if err != nil {
		log.Fatal(err.Error())
	}

	if err = db.Init(cfg.DBFile); err != nil {
		log.Fatal(err.Error())
	}

	if err = server.Run(cfg.Port, api.NewRouter()); err != nil {
		log.Fatal(err)
	}
}
