package database

import (
	"time"

	"github.com/gagliardetto/solana-go"
)

type Token struct {
	Ticker    string           `json:"ticker" bson:"ticker"`
	PublicKey solana.PublicKey `json:"publicKey" bson:"publicKey"`
	Decimals  int              `json:"decimals" bson:"decimals"`
}
type UserProfile struct {
	PublicKey solana.PublicKey `json:"publicKey" bson:"publicKey"`
	Signature solana.Signature `json:"signature" bson:"signature"`
	Name      string           `json:"name" bson:"name"`
	Nonce     string           `json:"nonce" bson:"nonce"`
	Stats     Stats            `json:"stats,omitempty" bson:"stats"`
	Image     string           `json:"image" bson:"image"`
}

type Stats struct {
	GameWon      uint64 `json:"gameWon"`
	GameLost     uint64 `json:"gameLost"`
	GamePlayed   uint64 `json:"gamePlayed"`
	TotalWagered uint64 `json:"totalWagered"`
	TotalWon     uint64 `json:"totalWon"`
}

type Level struct {
	Value  uint64 `json:"value" bson:"value"`
	XP     uint64 `json:"xp" bson:"xp"`
	Needed uint64 `json:"needed" bson:"needed"`
}

type Box struct {
	Id        string           `json:"id" bson:"_id,omitempty"`
	PublicKey solana.PublicKey `json:"publicKey" bson:"publicKey"`
	CDN       string           `json:"cdn"`
	Prizes    []interface{}
}

type TransactionHistory struct {
	Transaction string           `json:"transaction" bson:"transaction"`
	Wallet      solana.PublicKey `json:"wallet" bson:"wallet"`
	DateTime    time.Time        `json:"data" bson: "data"`
	Reward      uint64           `json:"reward" bson:"reward"`
}
