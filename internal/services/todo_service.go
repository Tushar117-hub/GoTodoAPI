package services

import (
	"gotodoapi/internal/models"
	"gotodoapi/internal/repositories"
)

type TodoService struct {
	Repo *repositories.TodoRepository
}

func NewTodoService(repo *repositories.TodoRepository) *TodoService {
	return &TodoService{Repo: repo}
}

// GetAllTodos returns []TodoResponseDTO
func (s *TodoService) GetAllTodos() ([]models.TodoResponseDTO, error) {
	todos, err := s.Repo.GetAll()
	if err != nil {
		return nil, err
	}

	var dtos []models.TodoResponseDTO
	for _, t := range todos {
		dtos = append(dtos, models.TodoResponseDTO{
			ID:          t.ID,
			Title:       t.Title,
			Description: t.Description,
			IsCompleted: t.IsCompleted,
			CreatedAt:   t.CreatedAt,
			UpdatedAt:   t.UpdatedAt,
		})
	}
	return dtos, nil
}

// CreateTodo
func (s *TodoService) CreateTodo(dto models.TodoCreateDTO) (models.TodoResponseDTO, error) {
	todo := &models.Todo{
		Title:       dto.Title,
		Description: dto.Description,
		IsCompleted: dto.IsCompleted,
	}

	err := s.Repo.Create(todo)
	if err != nil {
		return models.TodoResponseDTO{}, err
	}

	return models.TodoResponseDTO{
		ID:          todo.ID,
		Title:       todo.Title,
		Description: todo.Description,
		IsCompleted: todo.IsCompleted,
		CreatedAt:   todo.CreatedAt,
		UpdatedAt:   todo.UpdatedAt,
	}, nil
}

// UpdateTodo
func (s *TodoService) UpdateTodo(id int, dto models.TodoUpdateDTO) (models.TodoResponseDTO, error) {
	todo := &models.Todo{
		ID:          id,
		Title:       dto.Title,
		Description: dto.Description,
		IsCompleted: dto.IsCompleted,
	}

	err := s.Repo.Update(todo)
	if err != nil {
		return models.TodoResponseDTO{}, err
	}

	return models.TodoResponseDTO{
		ID:          todo.ID,
		Title:       todo.Title,
		Description: todo.Description,
		IsCompleted: todo.IsCompleted,
		CreatedAt:   todo.CreatedAt,
		UpdatedAt:   todo.UpdatedAt,
	}, nil
}
