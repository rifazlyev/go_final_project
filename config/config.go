package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Port   string
	DBFile string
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

	return Config{Port: port, DBFile: dbFilePath}, nil
}
