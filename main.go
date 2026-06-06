// main.go
//
// ─────────────────────────────────────────────────────────────────────────────
//  LIBRA — Entry Point
//  Loads .env → connects DB → mounts Gin router → starts server
// ─────────────────────────────────────────────────────────────────────────────

package main

import (
	/* Standard library */
	"fmt"
	"log"
	"os"

	/* External packages */
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	/* Internal packages */
	"LibraBackend/internale/database"
	"LibraBackend/internale/routes"
)

var (
	host string
	port string
)

func init() {
	fmt.Println("[Libra API]")
	fmt.Println("Loading environment variables...")

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Failed to load .env file")
	}

	host = os.Getenv("HOST")
	port = os.Getenv("PORT")

	if host == "" || port == "" {
		log.Fatal("HOST or PORT missing in .env")
	}

	if os.Getenv("JWT_SECRET") == "" {
		log.Fatal("JWT_SECRET missing in .env — add a strong random string")
	}

	fmt.Println("Environment variables loaded successfully")

	database.ConnectDB()
}

func main() {
	// ── Gin engine ────────────────────────────────────────────────────────
	r := gin.Default()

	// ── CORS — allow requests from any origin ────────────────────────────
	// This is needed so your Flutter app (on device or emulator) can call the API.
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// ── Health check ──────────────────────────────────────────────────────
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Libra API is running", "version": "1.0.0"})
	})

	// ── Register route groups ─────────────────────────────────────────────
	routes.RegisterAuthRoutes(r)

	// ── Start server ──────────────────────────────────────────────────────
	address := host + ":" + port
	fmt.Printf("Starting Gin server on %s\n", address)

	if err := r.Run(address); err != nil {
		log.Fatal(err)
	}
}
