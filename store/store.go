package store

import (
	"go-ass/models"
	"sync"
)

type TransactionStore struct {
	Data map[string]models.Transaction 
	Mu   sync.RWMutex
}

var Store = TransactionStore {
	Data: make(map[string]models.Transaction),
}