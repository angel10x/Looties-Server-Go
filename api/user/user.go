package user

import (
	"backend/database"
	"backend/env"
	"backend/vsolana"
	"context"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"time"

	"github.com/dgrijalva/jwt-go"
	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/gofiber/fiber/v2"
	"github.com/near/borsh-go"
	"go.mongodb.org/mongo-driver/bson"
)

var (
	secretKey = []byte("1283psword023")
)

type GlobalPool struct {
	SuperAdmin   solana.PublicKey
	TokenAddress []solana.PublicKey
	TokenCount   uint64
	Boxes        []solana.PublicKey
}
type Reward struct {
	Name              string           `json:"name" bson:"name"`
	Description       string           `json:"description" bson:"description"`
	ImageUrl          string           `json:"imageUrl" bson:"imageUrl"`
	RewardType        uint8            `json:"rewardType" bson:"rewardType"`
	Chance            uint16           `json:"chance" bson:"chance"`
	Sol               uint64           `json:"sol" bson:"sol"`
	Token             uint64           `json:"token" bson:"token"`
	TokenAddress      solana.PublicKey `json:"tokenAddress" bson:"tokenAddress"`
	CollectionAddress solana.PublicKey `json:"collectionAddress" bson:"collectionAddress"`
}
type BoxPool struct {
	Admin       solana.PublicKey `json:"admin" bson:"admin"`
	SolAmount   uint64           `json:"solAmount" bson:"solAmount"`
	TokenAmount [20]uint64       `json:"tokenAmount" bson:"tokenAmount"`
	Name        string           `json:"name" bson:"name"`
	Description string           `json:"description" bson:"description"`
	ImageUrl    string           `json:"imageUrl" bson:"imageUrl"`
	PriceInSol  uint64           `json:"priceInSol" bson:"priceInSol"`
	Prizes      solana.PublicKey `json:"prizes" bson:"prizes"`
	Rewards     []Reward         `json:"rewards" bson:"rewards"`
}

func GetGlobalPool(client *rpc.Client, programID solana.PublicKey) (*GlobalPool, error) {
	// The address of the global pool account needs to be known or derived
	seed := []byte("global-authority")
	// Derive the program address (PDA)
	globalPoolAddress, _, err := solana.FindProgramAddress(
		[][]byte{seed},
		programID,
	)
	if err != nil {
		return nil, err
	}
	fmt.Println("globalPoolAddress:", globalPoolAddress)
	accountInfo, err := client.GetAccountInfoWithOpts(
		context.Background(),
		globalPoolAddress,
		&rpc.GetAccountInfoOpts{
			Encoding: solana.EncodingBase64,
		},
	)

	if err != nil {
		return nil, err
	}

	var globalPool GlobalPool
	err = borsh.Deserialize(&globalPool, accountInfo.Value.Data.GetBinary()[8:])
	if err != nil {
		return nil, err
	}

	return &globalPool, nil
}

func GetBoxPool(client *rpc.Client, boxAddress solana.PublicKey) (*BoxPool, error) {
	accountInfo, err := client.GetAccountInfoWithOpts(
		context.Background(),
		boxAddress,
		&rpc.GetAccountInfoOpts{
			Encoding: solana.EncodingBase64,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("error getting box pool account info: %w", err)
	}

	// Decode the data into the BoxPool struct
	var boxPool BoxPool
	rawData := accountInfo.Value.Data.GetBinary()[8:]
	// Assuming Borsh serialization; adjust as necessary
	err = borsh.Deserialize(&boxPool, rawData)
	if err != nil {
		return nil, fmt.Errorf("error deserializing box pool data: %w", err)
	}

	return &boxPool, nil
}

func HandleGetAll(c *fiber.Ctx) error {

	client := rpc.New(rpc.DevNet_RPC) // Use the appropriate RPC endpoint

	programID := solana.MustPublicKeyFromBase58(env.GetProgramId())

	// Fetch GlobalPool data
	globalPool, err := GetGlobalPool(client, programID)
	if err != nil {
		log.Fatalf("Failed to fetch global pool: %v", err)
	}
	//fmt.Printf("Global Pool: %+v\n", globalPool)
	for _, boxAddress := range globalPool.Boxes {
		
		boxPool, err := GetBoxPool(client, boxAddress)
		if err != nil {
			log.Fatalf("Failed to load box pool: %v", err)
		}
		
		var box BoxPool
		err = database.FindOne("boxes", bson.M{"Prizes": boxPool.Prizes}, &box)
		if err != nil {
			database.InsertOne("boxes", boxPool)
		} 
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Successfully Fetched"})
}

func HandleAllBox(c *fiber.Ctx) error {
	var boxes []BoxPool
	err := database.Find("boxes", bson.M{}, &boxes)
	if err != nil {
		return JSONError(c, fiber.StatusBadRequest, err)
	}
	return c.Status(fiber.StatusOK).JSON(boxes)
}

func generateNonce() string {
	rand.Seed(time.Now().UnixNano())
	// We ensure the first digit is not zero by adding 100000 (smallest 6 digit number)
	randomNumber := rand.Intn(899999) + 100000
	return fmt.Sprintf("%d", randomNumber)
}
func SetUserGroup(group fiber.Router) {

	group.Post("/name/change/+", HandleProfileNameSET)
	group.Get("/profile/+", HandleProfileGET)

	//group.Get("/user/+", HandleUserGET)
	group.Post("/signup/+", HandleUserRegister)
	group.Post("/signin/+", HandleUserLogin)
	group.Post("/fetchAllBox", HandleGetAll)
	group.Post("/getAllBox", HandleAllBox)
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
	user := database.NewTempUser(publicKey, nonce)
	if err := database.FindOne(
		"users",
		bson.M{"publicKey": publicKey},
		&user,
	); err != nil {
		database.InsertOne("users", user)
	} else {

		update := bson.M{"$set": bson.M{
			"publicKey": user.PublicKey,
			"nonce":     nonce,
			// Add other fields to update here
		}}
		if err := database.UpdateOne(
			"users",
			bson.M{"publicKey": publicKey},
			update,
			true,
		); err != nil {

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
	claims["exp"] = time.Now().Add(time.Hour * 24).Unix() // Token expires in 24 hours

	// Sign the token with the secret key
	tokenString, err := token.SignedString(secretKey)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}
