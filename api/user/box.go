package user

import (
	"backend/database"
	"backend/env"
	"backend/stream"
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/dgrijalva/jwt-go"
	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/gofiber/fiber/v2"
	"github.com/near/borsh-go"
	"go.mongodb.org/mongo-driver/bson"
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

var (
	Box *stream.Stream
)

func init() {
	Box = stream.New()
	go Box.Start()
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

func OpenBox(c *fiber.Ctx) error {
	userClaims, ok := c.Locals("user").(*jwt.MapClaims)
	if !ok || userClaims == nil {
		return JSONError(c, fiber.StatusUnauthorized, errors.New("unauthorized access"))
	}

	publicKey, ok := (*userClaims)["publicKey"].(string)
	if !ok {
		return JSONError(c, fiber.StatusBadRequest, errors.New("invalid public key"))
	}
	userName, ok := (*userClaims)["username"].(string)
	if !ok {
		return JSONError(c, fiber.StatusBadRequest, errors.New("invalid user name"))
	}

	boxAddress := c.FormValue("box")
	if boxAddress == "" {
		return JSONError(c, fiber.StatusBadRequest, errors.New("box address is required"))
	}

	reward := c.FormValue("reward")
	if reward == "" {
		return JSONError(c, fiber.StatusBadRequest, errors.New("reward is required"))
	}
	Box.PublishJSON(fiber.Map{
		"type": "OpenBox",
		"value": fiber.Map{
			"user":      userName,
			"publicKey": publicKey,
			"box":       boxAddress,
			"reward":    reward,
		},
	})
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Successfully Published"})
}
