package app

import (
	"context"
	"os"
	"practice3/internal/repository/_postgres"
	"practice3/pkg/modules"
	"time"
)

func Run() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	dbConfig := initPostgreConfig()
	_postgre := _postgres.NewPGXDialect(ctx, dbConfig)

	StartHTTP(_postgre.DB)
}

func getEnv(key, def string) string {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	return v
}

func initPostgreConfig() *modules.PostgreConfig {
	return &modules.PostgreConfig{
		Host:        getEnv("DB_HOST", "db"),
		Port:        getEnv("DB_PORT", "5432"),
		Username:    getEnv("DB_USER", "postgres"),
		Password:    getEnv("DB_PASSWORD", "das123opa"),
		DBName:      getEnv("DB_NAME", "mydb"),
		SSLMode:     "disable",
		ExecTimeout: 5 * time.Second,
	}
}
