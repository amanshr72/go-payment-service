package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go-ass/models"
	"go-ass/services"
	"go-ass/store"
	"net/http"
)

type CreateTransactionRequest struct {
	Amount int `json:"amount"`
	ReferenceId string `json:"referenceId"`
} 

func CreateTransaction(c *gin.Context) {
	var req CreateTransactionRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request.",
		})
		return
	}

	transaction := models.Transaction{
		Id: uuid.New().String(),
		Amount: req.Amount,
		ReferenceID: req.ReferenceId,
		Status: "processing",
	}

	store.Store.Mu.Lock()
	store.Store.Data[transaction.Id] = transaction
	store.Store.Mu.Unlock()

	go services.ProcessTransaction(transaction.Id)

	c.JSON(http.StatusOK, transaction)
}

func GetTransactionById(c *gin.Context){
	id:= c.Param("id")

	store.Store.Mu.RLock()
	transaction, exist := store.Store.Data[id]
	store.Store.Mu.RUnlock()

	if !exist {
		c.JSON(http.StatusNotFound, gin.H{
			"error" : "Transaction not found, Invalid Id.",
		})
		return
	}

	c.JSON(http.StatusOK, transaction)
}

func GetStats(c *gin.Context){
	stats := map[string]int{
		"total": 0,
		"processing": 0,
		"success": 0,
		"failed": 0,
	}

	store.Store.Mu.RLock()
	defer store.Store.Mu.RUnlock()

	for _, txn := range store.Store.Data {
		stats["total"]++

		switch txn.Status {
			case "processing": 
				stats["processing"]++
			case "success":
				stats["success"]++
			case "failed":
				stats["failed"]++
		}
	}

	c.JSON(http.StatusOK, stats)
}