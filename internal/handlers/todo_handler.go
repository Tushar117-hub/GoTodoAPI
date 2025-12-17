package handlers

import (
	"strconv"

	"gotodoapi/internal/models"
	"gotodoapi/internal/services"

	"github.com/gofiber/fiber/v2"
)

type TodoHandler struct {
	Service *services.TodoService
}

func NewTodoHandler(service *services.TodoService) *TodoHandler {
	return &TodoHandler{Service: service}
}

// GetAllTodos godoc
// @Summary Get all todos
// @Description Retrieve all todos from the database
// @Tags Todos
// @Produce json
// @Success 200 {array} models.TodoResponseDTO
// @Failure 500 {object} map[string]string
// @Router /todos [get]
func (h *TodoHandler) GetAllTodos(c *fiber.Ctx) error {
	todos, err := h.Service.GetAllTodos()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch todos"})
	}
	return c.JSON(todos)
}

// CreateTodo godoc
// @Summary Create a new todo
// @Description Create a todo with title, description, and completion status
// @Tags Todos
// @Accept json
// @Produce json
// @Param todo body models.TodoCreateDTO true "Todo data"
// @Success 201 {object} models.TodoResponseDTO
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /todos [post]
func (h *TodoHandler) CreateTodo(c *fiber.Ctx) error {
	var dto models.TodoCreateDTO
	if err := c.BodyParser(&dto); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	todo, err := h.Service.CreateTodo(dto)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create todo"})
	}

	return c.Status(fiber.StatusCreated).JSON(todo)
}

// UpdateTodo godoc
// @Summary Update a todo
// @Description Update a todo by ID
// @Tags Todos
// @Accept json
// @Produce json
// @Param id path int true "Todo ID"
// @Param todo body models.TodoUpdateDTO true "Todo data"
// @Success 200 {object} models.TodoResponseDTO
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /todos/{id} [put]
func (h *TodoHandler) UpdateTodo(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid ID"})
	}

	var dto models.TodoUpdateDTO
	if err := c.BodyParser(&dto); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	todo, err := h.Service.UpdateTodo(id, dto)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update todo"})
	}

	return c.JSON(todo)
}
