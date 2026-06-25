package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Port     string
	DBFile   string
	Password string
}

func Load() (Config, error) {
	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}

	if p, err := strconv.Atoi(port); err != nil || p < 1 || p > 65535 {
		return Config{}, fmt.Errorf("invalid port:%s", port)
	}

	dbFilePath := os.Getenv("TODO_DBFILE")
	if dbFilePath == "" {
		dbFilePath = "scheduler.db"
	}

	password := os.Getenv("TODO_PASSWORD")

	return Config{Port: port, DBFile: dbFilePath, Password: password}, nil
}
