package main

import (
	"log"

	"app/source/configuration"
	"app/source/database"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	env, err := configuration.Load()
	if err != nil {
		return err
	}

	db, err := database.Connect(env.DatabaseURL)
	if err != nil {
		return err
	}
	if err := database.Migrate(db); err != nil {
		return err
	}
	rdb, err := database.ConnectRedis(env.RedisURL)
	if err != nil {
		return err
	}

	router, err := NewRouter(db, rdb, env)
	if err != nil {
		return err
	}
	return router.Run(":" + env.Port)
}
