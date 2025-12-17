package main

import (
	"log"

	"gotodoapi/internal/db"
	"gotodoapi/internal/handlers"
	"gotodoapi/internal/repositories"
	"gotodoapi/internal/services"

	_ "gotodoapi/docs" // swag generated docs

	"github.com/gofiber/fiber/v2"
	swagger "github.com/gofiber/swagger"
)

func main() {
	// 1️⃣ Connect to DB
	if err := db.Connect(); err != nil {
		log.Fatal("Failed to connect to DB:", err)
	}

	// 2️⃣ Initialize repo, service, handler
	todoRepo := repositories.NewTodoRepository(db.DB)
	todoService := services.NewTodoService(todoRepo)
	todoHandler := handlers.NewTodoHandler(todoService)

	// 3️⃣ Create Fiber app
	app := fiber.New()

	// 4️⃣ Routes
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Go Todo API is running ✅")
	})

	app.Get("/todos", todoHandler.GetAllTodos)
	app.Post("/todos", todoHandler.CreateTodo)
	app.Put("/todos/:id", todoHandler.UpdateTodo)

	// 5️⃣ Swagger route
	app.Get("/swagger/*", swagger.HandlerDefault) // works with gofiber/swagger v1.1.1

	// 6️⃣ Start server
	log.Fatal(app.Listen(":8080"))
}
