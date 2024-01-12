package user

import (
	"backend/database"
	"backend/vsolana"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"time"

	"github.com/dgrijalva/jwt-go"
	"github.com/gagliardetto/solana-go"
	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

var (
	secretKey = []byte("1283psword023")
)

func generateNonce() string {
	rand.Seed(time.Now().UnixNano())
	// We ensure the first digit is not zero by adding 100000 (smallest 6 digit number)
	randomNumber := rand.Intn(899999) + 100000
	return fmt.Sprintf("%d", randomNumber)
}
func SetUserGroup(group fiber.Router) {

	group.Post("/name/change/+", HandleProfileNameSET)
	group.Get("/profile/+", HandleProfileGET)
	// ProfileImageSet
	group.Post("/image/change/+", HandleProfileImageSET)
	//group.Get("/user/+", HandleUserGET)
	group.Post("/signup/+", HandleUserRegister)
	group.Post("/signin/+", HandleUserLogin)
	group.Post("/fetchAllBox", HandleGetAll)
	group.Post("/getAllBox", HandleAllBox)
	group.Post("/openBox", JWTProtected(), OpenBox)
	group.Post("/saveTransaction", HandleSaveTransaction)

	wsGroup := group.Group("/ws")
	SetWSGroup(wsGroup)
}

func HandleUserGET(c *fiber.Ctx) error {
	log.Print(c.Params("+"))
	return c.SendString("true")
}

func HandleUserLogin(c *fiber.Ctx) error {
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
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "User not found",
		})
	}
	signature, err := solana.SignatureFromBase58(c.FormValue("signature"))
	if err != nil {
		return JSONError(c, fiber.StatusBadRequest, err)
	}

	msg := []byte(fmt.Sprintf("Looties: %s", publicKey.String()+user.Nonce))
	if !vsolana.VerifySignature(signature, publicKey, msg) {
		return JSONError(c, fiber.StatusBadRequest, errors.New("invalid signature"))
	}
	user = database.NewUser1(publicKey, signature)

	update := bson.M{"$set": bson.M{
		"publicKey": user.PublicKey,
		"signature": signature,
	}}
	if err := database.UpdateOne(
		"users",
		bson.M{"publicKey": publicKey},
		update,
		true,
	); err != nil {

	}
	token, err := generateJWT(user)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Internal server error")
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"token": token})

}

func HandleUserRegister(c *fiber.Ctx) error {
	publicKey, err := solana.PublicKeyFromBase58(c.Params("+"))
	if err != nil {
		return JSONError(c, fiber.StatusBadRequest, err)
	}

	nonce := generateNonce()
	fmt.Println("new nonce", nonce)

	user := database.NewTempUser(publicKey, nonce)
	err = database.FindOne(
		"users",
		bson.M{"publicKey": publicKey},
		&user,
	)
	if err != nil {
		if err != mongo.ErrNoDocuments {
			return JSONError(c, fiber.StatusInternalServerError, err)
		}
		if err := database.InsertOne("users", user); err != nil {
			return JSONError(c, fiber.StatusInternalServerError, err)
		}
	} else {
		update := bson.M{
			"$set": bson.M{
				"publicKey": user.PublicKey,
				"nonce":     nonce,
				// Add other fields to update here
			},
		}
		if err := database.UpdateOne("users", bson.M{"publicKey": publicKey}, update, true); err != nil {
			return JSONError(c, fiber.StatusInternalServerError, err)
		}
	}

	return c.Status(fiber.StatusOK).JSON(nonce)
}


func JSONError(c *fiber.Ctx, status int, err error) error {
	return c.Status(status).JSON(fiber.Map{
		"message": err.Error(),
	})
}

func generateJWT(user database.UserProfile) (string, error) {
	token := jwt.New(jwt.SigningMethodHS256)
	claims := token.Claims.(jwt.MapClaims)
	claims["publicKey"] = user.PublicKey
	claims["username"] = user.Name
	claims["exp"] = time.Now().Add(time.Hour * 24).Unix() // Token expires in 24 hours

	// Sign the token with the secret key
	tokenString, err := token.SignedString(secretKey)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}
func JWTProtected() fiber.Handler {
	return func(c *fiber.Ctx) error {
		tokenString := c.Get("Authorization")

		if tokenString == "" {
			return JSONError(c, fiber.StatusUnauthorized, errors.New("missing or malformed JWT"))
		}

		token, err := jwt.ParseWithClaims(tokenString, &jwt.MapClaims{}, func(token *jwt.Token) (interface{}, error) {
			return secretKey, nil
		})

		if err != nil || !token.Valid {
			return JSONError(c, fiber.StatusUnauthorized, errors.New("invalid JWT"))
		}

		if claims, ok := token.Claims.(*jwt.MapClaims); ok && token.Valid {

			c.Locals("user", claims)
			return c.Next()
		} else {
			return JSONError(c, fiber.StatusUnauthorized, errors.New("invalid JWT"))
		}
	}
}
