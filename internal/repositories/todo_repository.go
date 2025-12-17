package repositories

import (
	"gotodoapi/internal/models"

	"gorm.io/gorm"
)

type TodoRepository struct {
	DB *gorm.DB
}

func NewTodoRepository(db *gorm.DB) *TodoRepository {
	return &TodoRepository{DB: db}
}

// GET ALL
func (r *TodoRepository) GetAll() ([]models.Todo, error) {
	var todos []models.Todo
	result := r.DB.Where("is_deleted = false").Find(&todos)
	return todos, result.Error
}

// CREATE
func (r *TodoRepository) Create(todo *models.Todo) error {
	return r.DB.Create(todo).Error
}

// UPDATE
func (r *TodoRepository) Update(todo *models.Todo) error {
	return r.DB.Save(todo).Error
}
