package user

import (
	"errors"
	"fmt"

	"backend/database"

	"github.com/gagliardetto/solana-go"
	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

type ProfileBody database.UserProfile

// HandleProfileNameSET Set Name
func HandleProfileNameSET(c *fiber.Ctx) error {
	publicKey, err := solana.PublicKeyFromBase58(c.Params("+"))
	if err != nil {
		return JSONError(c, fiber.StatusBadRequest, err)
	}

	body := new(ProfileBody)
	err = c.BodyParser(body)
	if err != nil {
		fmt.Println(err)
		return JSONError(c, fiber.StatusBadRequest, err)
	}

	if body.Name == "" {
		return JSONError(c, fiber.StatusBadRequest, errors.New("invalid name"))
	}

	if err := database.UpdateOne(
		"users",
		bson.M{"publicKey": publicKey},
		bson.M{"$set": bson.M{"name": body.Name}},
		false,
	); err != nil {
		return JSONError(c, fiber.StatusBadRequest, err)
	}

	return c.Status(fiber.StatusOK).JSON(body.Name)
}

// HandleProfileGet Fetch Entire Profile
func HandleProfileGET(c *fiber.Ctx) error {
	publicKey, err := solana.PublicKeyFromBase58(c.Params("+"))
	if err != nil {
		return JSONError(c, fiber.StatusBadRequest, err)
	}

	user := database.NewUser(publicKey)
	if err := database.FindOne(
		"users",
		bson.M{"publicKey": publicKey},
		&user,
	); err != nil {
		return JSONError(c, fiber.StatusBadRequest, err)
	}

	return c.Status(fiber.StatusOK).JSON(user)
}
func HandleProfileImageSET(c *fiber.Ctx) error {
	publicKey, err := solana.PublicKeyFromBase58(c.Params("+"))
	if err != nil {
		return JSONError(c, fiber.StatusBadRequest, err)
	}

	body := new(ProfileBody)
	err = c.BodyParser(body)
	if err != nil {
		fmt.Println(err)
		return JSONError(c, fiber.StatusBadRequest, err)
	}

	if body.Image == "" {
		return JSONError(c, fiber.StatusBadRequest, errors.New("invalid image"))
	}

	if err := database.UpdateOne(
		"users",
		bson.M{"publicKey": publicKey},
		bson.M{"$set": bson.M{"image": body.Image}},
		false,
	); err != nil {
		return JSONError(c, fiber.StatusBadRequest, err)
	}

	return c.Status(fiber.StatusOK).JSON(body.Image)
}
