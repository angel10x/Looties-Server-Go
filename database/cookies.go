package database

import (
	"github.com/gofiber/fiber/v2/middleware/session"
	"github.com/gofiber/storage/redis"
)

var (
	CookieStore *session.Store
)

func init() {
	storage := redis.New(redis.Config{
		Host:     "127.0.0.1",
		Port:     6379,
		Password: "",
		Database: 1,
		Reset:    false,
	})

	CookieStore = session.New(session.Config{
		Storage: storage,
	})
}
