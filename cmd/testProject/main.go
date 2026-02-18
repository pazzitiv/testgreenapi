package main

import (
	"context"
	"log"

	"testProjectGreenAPI/internal/app"
)

func main() {
	ctx := context.Background()

	a := app.NewApp()
	err := a.Run(ctx)
	if err != nil {
		log.Printf("application shutdown with error: %v", err)
		return
	}
	log.Print("application shutdown")
}
