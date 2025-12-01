package main

import (
	"go-echo-google-social-login/config"
	"go-echo-google-social-login/routes"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	godotenv.Load()
	config.InitDB()
	r := echo.New()

	r.Use(middleware.Logger())
	r.Use(middleware.Recover())
	routes.RegisterRouter(r)
	port := os.Getenv("PORT")
	if port ==""{
		port = "8080"
	}
	log.Println("Server running on port", port) 
	r.Logger.Fatal(r.Start(":" + port))
}
