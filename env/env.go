package env

import (
	"errors"
	"os"

	"github.com/joho/godotenv"
)

var (
	environment = "devnet"
	databaseurl string
)

func init() {
	err := godotenv.Load()
	if err != nil {
		panic(err)
	}

	databaseurl = os.Getenv("DATABASE_URL")
	if databaseurl == "" {
		panic(errors.New("databaseurl is nil"))
	}
}

func Set(e string) {
	environment = e
}

func Get() string {
	return environment
}

func GetDatabaseURL() string {
	return databaseurl
}

func GetPort() string {
	switch environment {
	case "mainnet-beta":
		return ":4242"
	case "devnet":
		return ":4343"
	default:
		return ":4343"
	}
}

func GetHomePagePort() string {
	return ":4040"
}
