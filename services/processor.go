package services

import (
	"math/rand"
	"go-ass/store"
	"time"
)

func ProcessTransaction(transactionId string){
	delay := rand.Intn(4) + 2
	time.Sleep(time.Duration(delay) * time.Second)

	store.Store.Mu.Lock()
	defer store.Store.Mu.Unlock()

	transaction := store.Store.Data[transactionId]

	if rand.Intn(100) < 80 {
		transaction.Status = "success" 
	}else{
		transaction.Status = "failed" 
	}

	store.Store.Data[transactionId] = transaction 
}