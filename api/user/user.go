package user

import (
	"backend/database"
	"errors"
	"fmt"
	"log"

	"backend/vsolana"

	"github.com/gagliardetto/solana-go"
	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

func SetUserGroup(group fiber.Router) {

	group.Post("/user/name/change/+", HandleProfileNameSET)
	group.Get("/user/profile/+", HandleProfileGET)

	//group.Get("/user/+", HandleUserGET)
	group.Post("/user/+", HandleUserRegister)

	wsGroup := group.Group("/ws")
	SetWSGroup(wsGroup)

}

func HandleUserGET(c *fiber.Ctx) error {
	log.Print(c.Params("+"))
	return c.SendString("true")
}

func HandleUserRegister(c *fiber.Ctx) error {
	publicKey, err := solana.PublicKeyFromBase58(c.Params("+"))
	if err != nil {
		return JSONError(c, fiber.StatusBadRequest, err)
	}
	log.Print(c.FormValue("signature"))
	log.Print(publicKey.String())
	signature, err := solana.SignatureFromBase58(c.FormValue("signature"))
	if err != nil {
		return JSONError(c, fiber.StatusBadRequest, err)
	}
	msg := []byte(fmt.Sprintf("Looties: %s", publicKey.String()))
	if !vsolana.VerifySignature(signature, publicKey, msg) {
		return JSONError(c, fiber.StatusBadRequest, errors.New("invalid signature"))
	}
	user := database.NewUser1(publicKey, signature)
	if err := database.FindOne(
		"users",
		bson.M{"publicKey": publicKey},
		&user,
	); err != nil {

		database.InsertOne("users", user)
	}
	return c.Status(fiber.StatusOK).JSON(user)

}

func JSONError(c *fiber.Ctx, status int, err error) error {
	return c.Status(status).JSON(fiber.Map{
		"message": err.Error(),
	})
}
