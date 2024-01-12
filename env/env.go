package env

import (
	"errors"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

var (
	environment     = "devnet"
	port 			int
	databaseurl     string
	programId       string
	globalAuthority string
)

func init() {
	err := godotenv.Load()
	if err != nil {
		panic(err)
	}

	port, err = strconv.Atoi(os.Getenv("PORT"))
	if err != nil {
		panic(err)
	}
	databaseurl = os.Getenv("DATABASE_URL")
	if databaseurl == "" {
		panic(errors.New("databaseurl is nil"))
	}
	programId = os.Getenv("PROGRAM_ID")
	if programId == "" {
		panic(errors.New("ProgramID is nil"))
	}
	globalAuthority = os.Getenv("GLOBAL_AUTHORITY_SEED")
	if globalAuthority == "" {
		panic(errors.New("globalAuthority is nil"))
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

func GetProgramId() string {
	return programId
}

func getSeed() string {
	return globalAuthority
}

func GetPort() string {
	switch environment {
	case "mainnet-beta":
		return ":8080"
	case "devnet":
		return ":4343"
	default:
		return ":4343"
	}
}

func GetHomePagePort() int {
	return port
}