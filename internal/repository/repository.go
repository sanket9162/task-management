package repository

import (
	"context"

	"task-managements-system/internal/models"
)

type DatabaseRepo interface {
	// user methods
	CreateUser(ctx context.Context, user *models.User) error
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	GetUserByID(ctx context.Context, id string) (*models.User, error)
	CreateCategory(ctx context.Context, category *models.Category) error
	GetCategory(ctx context.Context, userID string) ([]*models.Category, error)
	DeleteCategory(ctx context.Context, id string, userID string) error
	GetCategoryByID(ctx context.Context, id string, userID string) (*models.Category, error)
	UpdateCategory(ctx context.Context, category *models.Category) error
	CreateTask(ctx context.Context, task *models.Task) error
	GetTasks(ctx context.Context, userID string, filters models.Filters) ([]*models.Task, models.Metadata, error)
	GetTaskByID(ctx context.Context, id string, userID string) (*models.Task, error)
	DeleteTask(ctx context.Context, id string, userID string) error
	UpdateTask(ctx context.Context, task *models.Task) error
}
