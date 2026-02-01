package main

import (
	"fmt"
	"log"

	"budget-app-golang/internal/modules/accounts"
	"budget-app-golang/internal/modules/cards"
	"budget-app-golang/internal/modules/goals"
	"budget-app-golang/internal/modules/subscriptions"
	"budget-app-golang/internal/modules/transactions"
	"budget-app-golang/internal/platform/storage"
)

func main() {
	log.Println("Starting Budget App Backend...")

	// 1. Initialize Platform
	db := storage.New()

	// 2. Initialize Modules
	accountsModule := accounts.New(db)
	cardsModule := cards.New(db)
	transactionsModule := transactions.New(db)
	subscriptionsModule := subscriptions.New(db)
	goalsModule := goals.New(db)

	// Prevent compiler "unused variable" errors
	_ = accountsModule
	_ = cardsModule
	_ = transactionsModule
	_ = subscriptionsModule
	_ = goalsModule

	fmt.Println("Server Started Successfully. Modules Initialized.")
	// In a real app, we would block here with a web server
}
