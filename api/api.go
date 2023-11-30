package api

import (
	"backend/api/user"

	"github.com/gofiber/fiber/v2"
)

func SetApiGroup(group fiber.Router) {
	userGroup := group.Group("/user")
	user.SetUserGroup(userGroup)
}
