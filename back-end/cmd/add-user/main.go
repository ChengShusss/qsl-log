package main

import (
	"flag"
	"fmt"
	"log"

	"golang.org/x/crypto/bcrypt"

	"github.com/chengshusss/sql-log/back-end/db"
	"github.com/chengshusss/sql-log/back-end/model"
)

// db global variable to use the database connection

func main() {
	// Define command line arguments
	username := flag.String("u", "", "User username (required)")
	password := flag.String("p", "", "User password (required)")
	flag.Parse()

	// Check if required arguments are provided
	if *username == "" || *password == "" {
		fmt.Println("Error: Both --username and --password are required")
		fmt.Println("Usage: go run main.go --username <username> --password <password>")
		flag.PrintDefaults()
		return
	}

	// Check if user already exists
	var existingUser model.User
	if err := db.GetDB().Where("username = ?", *username).First(&existingUser).Error; err == nil {
		log.Fatalf("Error: User with username '%s' already exists", *username)
	}

	// Hash the password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(*password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("Error: Failed to hash password: %v", err)
	}

	// Create new user
	user := model.User{
		Username: *username,
		Password: string(hashedPassword),
	}

	if err := db.GetDB().Create(&user).Error; err != nil {
		log.Fatalf("Error: Failed to create user: %v", err)
	}

	fmt.Printf("Success: User '%s' has been created with ID %d\n", user.Username, user.ID)
}
