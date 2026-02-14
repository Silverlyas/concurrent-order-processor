// Package models contains the data structures used in the order processing system.
package models

// Order represents a financial transaction for a specific user.
type Order struct {
	ID     int
	UserID int
	Amount int
}
