package main

import (
	"github.com/gin-gonic/gin"
	"go-ass/handlers"
)

func main () {
	router := gin.Default()

	router.POST("/transaction/store", handlers.CreateTransaction)
	router.GET("/transaction/:id", handlers.GetTransactionById)
	router.GET("/transaction/stats", handlers.GetStats)

	router.Run(":8081")
}