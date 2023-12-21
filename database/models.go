package database

import (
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
}

type Stats struct {
	GameWon      int `json:"gameWon"`
	GameLost     int `json:"gameLost"`
	GamePlayed   int `json:"gamePlayed"`
	TotalWagered int `json:"totalWagered"`
	TotalWon     int `json:"totalWon"`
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
