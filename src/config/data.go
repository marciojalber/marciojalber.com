package config

import "os"

type redisConfig struct {
	Host string
	Port int
	Pass string
}

type pgConfig struct {
	Host string
	Port int
	DB   string
	User string
	Pass string
}

var Redis = redisConfig{
	Host: "redis",
	Port: 6379,
	Pass: os.Getenv("REDIS_PASS"),
}

var Postgres = pgConfig{
	Host: "redis",
	Port: 5432,
	DB:   os.Getenv("PG_DB"),
	User: os.Getenv("PG_USER"),
	Pass: os.Getenv("PG_PASS"),
}
