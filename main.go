package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"shopping/models"
	"shopping/routes"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq" // imports the postgresql driver
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	// build database connection string
	// connStr := "user=postgres password=donotshare port=5434 dbname=shoppinglist sslmode=disable"
	godotenv.Load()

	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	port := os.Getenv("DB_PORT")
	name := os.Getenv("DB_NAME")
	sslmode := os.Getenv("SSL_MODE")
	host := os.Getenv("DB_HOST")

	connStr := fmt.Sprintf("host=%s user=%s password=%s port=%s dbname=%s sslmode=%s", host, user, password, port, name, sslmode)

	// connect to the database
	db, err := gorm.Open(postgres.Open(connStr), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatal("open db: ", err)
	}

	fmt.Println("Database connected")

	// run database migration tables
	err = db.AutoMigrate(&models.Item{})
	if err != nil {
		log.Fatal("Migrations: ", err)
	}

	// set up router
	r := routes.Router(db)

	// start the server
	fmt.Println("server is running")
	err = http.ListenAndServe(":8081", r)
	if err != nil {
		fmt.Println("errror starting server: ", err)
		return
	}
}
