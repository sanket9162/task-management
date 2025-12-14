package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"task-managements-system/internal/config"
	"task-managements-system/internal/models"
	"task-managements-system/internal/utils"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
)

func TestHandlers(t *testing.T) {
	// 1. Setup
	var app config.Config
	app.Auth = utils.Auth{
		Secret:        "secret",
		Issuer:        "test_issuer",
		Audience:      "test_audience",
		TokenExpiry:   time.Minute * 15,
		RefreshExpiry: time.Hour * 24,
		CookieName:    "refresh_token",
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	mockRepo := &MockRepo{}

	// Create the handler with dependencies
	h := NewHandler(&app, mockRepo, logger)

	t.Run("Login", func(t *testing.T) {
		// Calculate hash for "password"
		hash, _ := utils.HashPassword("password")
		// Update mock to return this hash
		mockRepo.GetUserByEmailFn = func(ctx context.Context, email string) (*models.User, error) {
			return &models.User{
				ID:           "test_user_id",
				Name:         "Test User",
				Email:        email,
				PasswordHash: hash,
			}, nil
		}

		payload := map[string]string{
			"email":    "test@example.com",
			"password": "password",
		}
		body, _ := json.Marshal(payload)
		req, _ := http.NewRequest("POST", "/login", bytes.NewBuffer(body))
		rr := httptest.NewRecorder()

		h.Login(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d. Body: %s", rr.Code, rr.Body.String())
		}
	})

	t.Run("Register", func(t *testing.T) {
		// Mock create user
		mockRepo.CreateUserFn = func(ctx context.Context, user *models.User) error {
			return nil
		}

		payload := map[string]string{
			"name":     "New User",
			"email":    "new@example.com",
			"password": "password123",
		}
		body, _ := json.Marshal(payload)
		req, _ := http.NewRequest("POST", "/register", bytes.NewBuffer(body))
		rr := httptest.NewRecorder()

		h.Register(rr, req)
		// Expect 201 Created
		if rr.Code != http.StatusCreated {
			t.Errorf("expected status 201, got %d. Body: %s", rr.Code, rr.Body.String())
		}
	})

	t.Run("CreateCategory", func(t *testing.T) {
		mockRepo.CreateCategoryFn = func(ctx context.Context, category *models.Category) error {
			category.ID = "generated_id"
			return nil
		}

		payload := map[string]string{
			"name":  "My Category",
			"color": "#FF0000",
		}
		body, _ := json.Marshal(payload)

		req, _ := http.NewRequest("POST", "/categories", bytes.NewBuffer(body))
		// Inject userID into context (simulating Auth middleware)
		ctx := context.WithValue(req.Context(), "userID", "test_user_id")
		req = req.WithContext(ctx)

		rr := httptest.NewRecorder()

		h.CreateCategory(rr, req)

		if rr.Code != http.StatusCreated {
			t.Errorf("expected status 201, got %d", rr.Code)
		}
	})

	t.Run("GetCategories", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/categories", nil)
		ctx := context.WithValue(req.Context(), "userID", "test_user_id")
		req = req.WithContext(ctx)

		rr := httptest.NewRecorder()

		h.GetCategories(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", rr.Code)
		}
	})

	t.Run("CreateTask", func(t *testing.T) {
		mockRepo.CreateTaskFn = func(ctx context.Context, task *models.Task) error {
			task.ID = "task_123"
			return nil
		}

		payload := map[string]interface{}{
			"category_id": "cat_1",
			"title":       "New Task",
			"status":      "pending",
			"priority":    "high",
		}
		body, _ := json.Marshal(payload)

		req, _ := http.NewRequest("POST", "/tasks", bytes.NewBuffer(body))
		ctx := context.WithValue(req.Context(), "userID", "test_user_id")
		req = req.WithContext(ctx)

		rr := httptest.NewRecorder()

		h.CreateTask(rr, req)

		if rr.Code != http.StatusCreated {
			t.Errorf("expected status 201, got %d. Body: %s", rr.Code, rr.Body.String())
		}
	})

	t.Run("GetTasks", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/tasks?page=1&page_size=10", nil)
		ctx := context.WithValue(req.Context(), "userID", "test_user_id")
		req = req.WithContext(ctx)

		rr := httptest.NewRecorder()

		h.GetTasks(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", rr.Code)
		}
	})

	t.Run("UpdateCategory", func(t *testing.T) {
		mockRepo.UpdateCategoryFn = func(ctx context.Context, category *models.Category) error {
			return nil
		}

		payload := map[string]string{
			"name":  "Updated Category",
			"color": "#00FF00",
		}
		body, _ := json.Marshal(payload)

		req, _ := http.NewRequest("PUT", "/categories/cat_1", bytes.NewBuffer(body))

		// Setup Chi Context for URL Param
		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("id", "cat_1")
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		// Auth context
		ctx := context.WithValue(req.Context(), "userID", "test_user_id")
		req = req.WithContext(ctx)

		rr := httptest.NewRecorder()
		h.UpdateCategory(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", rr.Code)
		}
	})

	t.Run("DeleteCategory", func(t *testing.T) {
		mockRepo.DeleteCategoryFn = func(ctx context.Context, id string, userID string) error {
			return nil
		}

		req, _ := http.NewRequest("DELETE", "/categories/cat_1", nil)

		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("id", "cat_1")
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		ctx := context.WithValue(req.Context(), "userID", "test_user_id")
		req = req.WithContext(ctx)

		rr := httptest.NewRecorder()
		h.DeleteCategory(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", rr.Code)
		}
	})

	t.Run("GetTaskByID", func(t *testing.T) {
		mockRepo.GetTaskByIDFn = func(ctx context.Context, id string, userID string) (*models.Task, error) {
			return &models.Task{ID: id, Title: "Single Task"}, nil
		}

		req, _ := http.NewRequest("GET", "/tasks/task_1", nil)

		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("id", "task_1")
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		ctx := context.WithValue(req.Context(), "userID", "test_user_id")
		req = req.WithContext(ctx)

		rr := httptest.NewRecorder()
		h.GetTaskByID(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", rr.Code)
		}
	})

	t.Run("UpdateTask", func(t *testing.T) {
		mockRepo.UpdateTaskFn = func(ctx context.Context, task *models.Task) error {
			return nil
		}

		payload := map[string]interface{}{
			"category_id": "cat_1",
			"title":       "Updated Task",
			"status":      "completed",
			"priority":    "low",
		}
		body, _ := json.Marshal(payload)

		req, _ := http.NewRequest("PUT", "/tasks/task_1", bytes.NewBuffer(body))

		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("id", "task_1")
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		ctx := context.WithValue(req.Context(), "userID", "test_user_id")
		req = req.WithContext(ctx)

		rr := httptest.NewRecorder()
		h.UpdateTask(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d. Body: %s", rr.Code, rr.Body.String())
		}
	})

	t.Run("DeleteTask", func(t *testing.T) {
		mockRepo.DeleteTaskFn = func(ctx context.Context, id string, userID string) error {
			return nil
		}

		req, _ := http.NewRequest("DELETE", "/tasks/task_1", nil)

		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("id", "task_1")
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		ctx := context.WithValue(req.Context(), "userID", "test_user_id")
		req = req.WithContext(ctx)

		rr := httptest.NewRecorder()
		h.DeleteTask(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", rr.Code)
		}
	})

	t.Run("Logout", func(t *testing.T) {
		req, _ := http.NewRequest("POST", "/logout", nil)
		rr := httptest.NewRecorder()

		h.Logout(rr, req)

		if rr.Code != http.StatusAccepted {
			t.Errorf("expected status 202, got %d", rr.Code)
		}

		// Verify cookie is expired
		cookies := rr.Result().Cookies()
		found := false
		for _, c := range cookies {
			if c.Name == "refresh_token" && c.MaxAge < 0 {
				found = true
			}
		}
		if !found {
			t.Error("expected expired refresh_token cookie")
		}
	})
	t.Run("RefreshToken", func(t *testing.T) {
		// Generate a valid refresh token
		jwtUser := &utils.JwtUser{ID: "test_user_id", Name: "Test User"}
		tokens, _ := app.Auth.GenerateTokenPair(jwtUser)

		mockRepo.GetUserByIDFn = func(ctx context.Context, id string) (*models.User, error) {
			return &models.User{ID: id, Name: "Test User"}, nil
		}

		req, _ := http.NewRequest("POST", "/refresh", nil)
		req.AddCookie(&http.Cookie{
			Name:     "refresh_token",
			Value:    tokens.RefreshToken,
			HttpOnly: true,
		})

		rr := httptest.NewRecorder()
		h.RefreshToken(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", rr.Code)
		}
	})

	t.Run("Login_InvalidCredentials", func(t *testing.T) {
		// Mock returns hash for "password", we send "wrong_password"
		hash, _ := utils.HashPassword("password")
		mockRepo.GetUserByEmailFn = func(ctx context.Context, email string) (*models.User, error) {
			return &models.User{PasswordHash: hash}, nil
		}

		payload := map[string]string{
			"email":    "test@example.com",
			"password": "wrong_password",
		}
		body, _ := json.Marshal(payload)

		req, _ := http.NewRequest("POST", "/login", bytes.NewBuffer(body))
		rr := httptest.NewRecorder()

		h.Login(rr, req)

		if rr.Code != http.StatusBadRequest {
			t.Errorf("expected status 400 for invalid password, got %d", rr.Code)
		}
	})

	t.Run("Register_ValidationError", func(t *testing.T) {
		// Missing password
		payload := map[string]string{
			"name":  "New User",
			"email": "invalid-email",
		}
		body, _ := json.Marshal(payload)

		req, _ := http.NewRequest("POST", "/register", bytes.NewBuffer(body))
		rr := httptest.NewRecorder()

		h.Register(rr, req)

		if rr.Code != http.StatusBadRequest {
			t.Errorf("expected status 400 for validation error, got %d", rr.Code)
		}
	})
}
