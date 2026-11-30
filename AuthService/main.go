package main

import (
	"AuthinGo/app"
	config "AuthinGo/config/db"
	"fmt"
	"log"
)

func main() {
	fmt.Println("This is the Main Server Running")
	cfg := app.Config{
		Addr: ":3001",
	}
	application := app.NewApp()
	application.Config = cfg

	fmt.Println("The Server is Running on Port :", cfg.Addr)
	config.SetupDB()

	if err := application.Run(); err != nil {
		log.Fatal(err)
	}
}
