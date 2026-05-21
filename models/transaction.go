package models

type Transaction struct {
	Id string `json:"transactionId"`
	Amount int `json:"amount"`
	ReferenceID string `json:"referenceId"`
	Status string `json:"status"`
}