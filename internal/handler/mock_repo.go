package handler

import (
	"context"
	"task-managements-system/internal/models"
)

type MockRepo struct {
	CreateUserFn      func(ctx context.Context, user *models.User) error
	GetUserByEmailFn  func(ctx context.Context, email string) (*models.User, error)
	GetUserByIDFn     func(ctx context.Context, id string) (*models.User, error)
	CreateCategoryFn  func(ctx context.Context, category *models.Category) error
	GetCategoryFn     func(ctx context.Context, userID string) ([]*models.Category, error)
	GetCategoryByIDFn func(ctx context.Context, id string, userID string) (*models.Category, error)
	GetTasksFn        func(ctx context.Context, userID string, filters models.Filters) ([]*models.Task, models.Metadata, error)
	CreateTaskFn      func(ctx context.Context, task *models.Task) error

	// New hooks
	DeleteCategoryFn func(ctx context.Context, id string, userID string) error
	UpdateCategoryFn func(ctx context.Context, category *models.Category) error
	GetTaskByIDFn    func(ctx context.Context, id string, userID string) (*models.Task, error)
	DeleteTaskFn     func(ctx context.Context, id string, userID string) error
	UpdateTaskFn     func(ctx context.Context, task *models.Task) error
}

func (m *MockRepo) CreateUser(ctx context.Context, user *models.User) error {
	if m.CreateUserFn != nil {
		return m.CreateUserFn(ctx, user)
	}
	return nil
}

func (m *MockRepo) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	if m.GetUserByEmailFn != nil {
		return m.GetUserByEmailFn(ctx, email)
	}
	return &models.User{
		ID:           "test_user_id",
		Name:         "Test User",
		Email:        email,
		PasswordHash: "$2a$14$ajq8Q7fM.R.z.k.z.k.z.k.z.k.z.k.z.k.z.k.z.k.z.k", // mocked hash
	}, nil
}

func (m *MockRepo) GetUserByID(ctx context.Context, id string) (*models.User, error) {
	if m.GetUserByIDFn != nil {
		return m.GetUserByIDFn(ctx, id)
	}
	return &models.User{
		ID:    id,
		Name:  "Test User",
		Email: "test@example.com",
	}, nil
}

func (m *MockRepo) CreateCategory(ctx context.Context, category *models.Category) error {
	if m.CreateCategoryFn != nil {
		return m.CreateCategoryFn(ctx, category)
	}
	return nil
}

func (m *MockRepo) GetCategory(ctx context.Context, userID string) ([]*models.Category, error) {
	if m.GetCategoryFn != nil {
		return m.GetCategoryFn(ctx, userID)
	}
	return []*models.Category{
		{ID: "cat_1", Name: "Work"},
	}, nil
}

func (m *MockRepo) DeleteCategory(ctx context.Context, id string, userID string) error {
	if m.DeleteCategoryFn != nil {
		return m.DeleteCategoryFn(ctx, id, userID)
	}
	return nil
}

func (m *MockRepo) GetCategoryByID(ctx context.Context, id string, userID string) (*models.Category, error) {
	if m.GetCategoryByIDFn != nil {
		return m.GetCategoryByIDFn(ctx, id, userID)
	}
	return &models.Category{ID: id, Name: "Test Category"}, nil
}

func (m *MockRepo) UpdateCategory(ctx context.Context, category *models.Category) error {
	if m.UpdateCategoryFn != nil {
		return m.UpdateCategoryFn(ctx, category)
	}
	return nil
}

func (m *MockRepo) CreateTask(ctx context.Context, task *models.Task) error {
	if m.CreateTaskFn != nil {
		return m.CreateTaskFn(ctx, task)
	}
	return nil
}

func (m *MockRepo) GetTasks(ctx context.Context, userID string, filters models.Filters) ([]*models.Task, models.Metadata, error) {
	if m.GetTasksFn != nil {
		return m.GetTasksFn(ctx, userID, filters)
	}
	return []*models.Task{
		{ID: "task_1", Title: "Test Task"},
	}, models.Metadata{TotalRecords: 1}, nil
}

func (m *MockRepo) GetTaskByID(ctx context.Context, id string, userID string) (*models.Task, error) {
	if m.GetTaskByIDFn != nil {
		return m.GetTaskByIDFn(ctx, id, userID)
	}
	return &models.Task{ID: id, Title: "Test Task"}, nil
}

func (m *MockRepo) DeleteTask(ctx context.Context, id string, userID string) error {
	if m.DeleteTaskFn != nil {
		return m.DeleteTaskFn(ctx, id, userID)
	}
	return nil
}

func (m *MockRepo) UpdateTask(ctx context.Context, task *models.Task) error {
	if m.UpdateTaskFn != nil {
		return m.UpdateTaskFn(ctx, task)
	}
	return nil
}
