package user

import (
	"backend/database"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

type TransactionHistory database.TransactionHistory

func HandleSaveTransaction(c *fiber.Ctx) error {
	// Parse the incoming JSON request into a TransactionHistory struct
	var transactionHistory TransactionHistory
	if err := c.BodyParser(&transactionHistory); err != nil {
		return JSONError(c, fiber.StatusBadRequest, err)
	}

	// Check if a transaction with the same ID already exists
	var existingTransaction TransactionHistory
	if err := database.FindOne(
		"transaction_history",
		bson.M{"transaction": transactionHistory.Transaction},
		&existingTransaction,
	); err == nil {
		// Transaction already exists, so you can choose to update it or return an error
		return JSONError(c, fiber.StatusConflict, err)
	}

	// Insert the new transaction into the database
	if err := database.InsertOne("transaction_history", transactionHistory); err != nil {
		return JSONError(c, fiber.StatusInternalServerError, err)
	}

	// Return success response
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Transaction saved successfully",
	})
}
