package main

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"

	// Import the model package using module path

	"github.com/chengshusss/sql-log/back-end/db"
	"github.com/chengshusss/sql-log/back-end/model"
)

func init() {
	// Migrate the schema
	db.GetDB().AutoMigrate(&model.User{}, &model.QSLRecord{}, &model.RefreshToken{})
}

func main() {
	app := fiber.New()

	// Middleware
	app.Use(cors.New(cors.Config{
		AllowCredentials: true,
		AllowOrigins:     "http://localhost:5173", // Frontend URL
	}))
	app.Use(logger.New())

	// Routes
	api := app.Group("/api")

	// User routes
	// do not allow register via api, only by cmd
	// api.Post("/register", Register)
	api.Post("/login", Login)
	api.Post("/refresh-token", RefreshToken)

	// QSL routes (protected)
	qsl := api.Group("/qsl")
	qsl.Use(AuthMiddleware)
	qsl.Get("/", GetQSLRecords)
	qsl.Post("/", CreateQSLRecord)
	qsl.Put("/:id", UpdateQSLRecord)
	qsl.Delete("/:id", DeleteQSLRecord)

	// Serve static files from the frontend build directory
	app.Static("/", "./dist")

	// Catch-all route: Serve index.html for any other paths (SPA routing support)
	app.Get("/*", func(c *fiber.Ctx) error {
		return c.SendFile("./dist/index.html")
	})

	// Run server
	err := app.Listen(":3000")
	if err != nil {
		panic(err)
	}
}
