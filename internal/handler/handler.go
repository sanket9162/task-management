package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"task-managements-system/internal/config"
	"task-managements-system/internal/models"
	"task-managements-system/internal/repository"
	"task-managements-system/internal/utils"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	App    *config.Config
	Repo   repository.DatabaseRepo
	Logger *slog.Logger
}

func NewHandler(app *config.Config, repo repository.DatabaseRepo, logger *slog.Logger) *Handler {
	return &Handler{
		App:    app,
		Repo:   repo,
		Logger: logger,
	}
}

func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello World"))
}

// Register create a new user
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Name     string `json:"name" validate:"required"`
		Email    string `json:"email" validate:"required,email"`
		Password string `json:"password" validate:"required,min=6"`
	}

	err := utils.ReadJSON(w, r, &payload)
	if err != nil {
		utils.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	// Validate input
	if err := utils.Validate(&payload); err != nil {
		utils.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	// Hash Password
	hashedPassword, err := utils.HashPassword(payload.Password)
	if err != nil {
		utils.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	// create User model
	user := &models.User{
		Name:         payload.Name,
		Email:        payload.Email,
		PasswordHash: hashedPassword,
	}

	// save to database
	err = h.Repo.CreateUser(r.Context(), user)
	if err != nil {
		// check for duplicate email
		if strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
			utils.ErrorJSON(w, errors.New("email already exists"), http.StatusConflict)
			return
		}

		h.Logger.Error(err.Error())
		utils.ErrorJSON(w, err, http.StatusInternalServerError)
		return
	}

	utils.WriteJSON(w, http.StatusCreated, map[string]string{"message": "user created successfully"})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	// read json payload
	var payload struct {
		Email    string `json:"email" validate:"required,email"`
		Password string `json:"password" validate:"required"`
	}

	err := utils.ReadJSON(w, r, &payload)
	if err != nil {
		utils.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	if err := utils.Validate(&payload); err != nil {
		utils.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	// validate user against database
	user, err := h.Repo.GetUserByEmail(r.Context(), payload.Email)
	if err != nil {
		utils.ErrorJSON(w, errors.New("invalid credentials"), http.StatusBadRequest)
		return
	}

	// check password
	valid, err := utils.CheckPassword(payload.Password, user.PasswordHash)
	if err != nil || !valid {
		utils.ErrorJSON(w, errors.New("invalid credentials"), http.StatusBadRequest)
		return
	}

	// 4. Generate Tokens
	jwtUser := &utils.JwtUser{
		ID:   user.ID,
		Name: user.Name,
	}

	tokens, err := h.App.Auth.GenerateTokenPair(jwtUser)
	if err != nil {
		h.Logger.Error(err.Error())
		utils.ErrorJSON(w, err, http.StatusInternalServerError)
		return
	}

	// 5. Set Refresh Cookie
	refreshCookie := h.App.Auth.GetRefreshCookie(tokens.RefreshToken)
	http.SetCookie(w, refreshCookie)

	// 6. Return Access Token
	utils.WriteJSON(w, http.StatusOK, tokens)
}

func (h *Handler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	for _, cookie := range r.Cookies() {
		if cookie.Name == h.App.Auth.CookieName {
			claims := &utils.Claims{}
			refreshToken := cookie.Value

			// parse the token to get the claims
			claims, err := h.App.Auth.ValidateToken(refreshToken)
			if err != nil {
				utils.ErrorJSON(w, errors.New("unauthorized"), http.StatusUnauthorized)
				return
			}

			// get the user id from the token claims
			userID := claims.Subject

			// Check if user exits
			user, err := h.Repo.GetUserByID(r.Context(), userID)
			if err != nil {
				utils.ErrorJSON(w, errors.New("unknown user"), http.StatusUnauthorized)
				return
			}

			jwtUser := &utils.JwtUser{
				ID:   user.ID,
				Name: user.Name,
			}

			tokenPairs, err := h.App.Auth.GenerateTokenPair(jwtUser)
			if err != nil {
				utils.ErrorJSON(w, errors.New("error generating tokens"), http.StatusUnauthorized)
				return
			}

			http.SetCookie(w, h.App.Auth.GetRefreshCookie(tokenPairs.RefreshToken))
			utils.WriteJSON(w, http.StatusOK, tokenPairs)
			return

		}
	}
	utils.ErrorJSON(w, errors.New("no refresh token"), http.StatusUnauthorized)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, h.App.Auth.GetExpiredRefreshCookie())
	w.WriteHeader(http.StatusAccepted)
}

func (h *Handler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)

	var payload struct {
		Name  string `json:"name" validate:"required"`
		Color string `json:"color" validate:"required,hexcolor"`
	}

	if err := utils.ReadJSON(w, r, &payload); err != nil {
		utils.ErrorJSON(w, err)
		return
	}

	if err := utils.Validate(&payload); err != nil {
		utils.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	category := &models.Category{
		UserID:    userID,
		Name:      payload.Name,
		Color:     payload.Color,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := h.Repo.CreateCategory(r.Context(), category); err != nil {
		h.Logger.Error(err.Error())
		utils.ErrorJSON(w, err, http.StatusInternalServerError)
		return
	}

	utils.WriteJSON(w, http.StatusCreated, category)
}

func (h *Handler) GetCategories(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)

	categories, err := h.Repo.GetCategory(r.Context(), userID)
	if err != nil {
		h.Logger.Error(err.Error())
		utils.ErrorJSON(w, err, http.StatusInternalServerError)
		return
	}

	utils.WriteJSON(w, http.StatusOK, categories)
}

func (h *Handler) UpdateCategory(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)

	categoryID := chi.URLParam(r, "id")
	if categoryID == "" {
		utils.ErrorJSON(w, errors.New("missing category ID"))
		return
	}

	var payload struct {
		Name  string `json:"name" validate:"required"`
		Color string `json:"color" validate:"required,hexcolor"`
	}

	if err := utils.ReadJSON(w, r, &payload); err != nil {
		utils.ErrorJSON(w, err)
		return
	}

	if err := utils.Validate(&payload); err != nil {
		utils.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	category := &models.Category{
		ID:        categoryID,
		UserID:    userID,
		Name:      payload.Name,
		Color:     payload.Color,
		UpdatedAt: time.Now(),
	}

	if err := h.Repo.UpdateCategory(r.Context(), category); err != nil {
		h.Logger.Error(err.Error())
		utils.ErrorJSON(w, err, http.StatusInternalServerError)
		return
	}

	utils.WriteJSON(w, http.StatusOK, map[string]string{"message": "category updated"})
}

func (h *Handler) DeleteCategory(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)
	categoryID := chi.URLParam(r, "id")

	if categoryID == "" {
		utils.ErrorJSON(w, errors.New("missing category ID"))
		return
	}

	if err := h.Repo.DeleteCategory(r.Context(), categoryID, userID); err != nil {
		h.Logger.Error(err.Error())
		utils.ErrorJSON(w, err, http.StatusInternalServerError)
		return
	}

	utils.WriteJSON(w, http.StatusOK, map[string]string{"message": "category deleted"})
}

func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)

	var payload struct {
		CategoryID  string `json:"category_id" validate:"required"`
		Title       string `json:"title" validate:"required"`
		Description string `json:"description"`
		Status      string `json:"status" validate:"required,oneof=pending in-progress completed"`
		Priority    string `json:"priority" validate:"required,oneof=low medium high"`
		DueDate     string `json:"due_date"`
	}

	if err := utils.ReadJSON(w, r, &payload); err != nil {
		utils.ErrorJSON(w, err)
		return
	}

	if err := utils.Validate(&payload); err != nil {
		utils.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	// parse DueDate
	var parsed *time.Time
	if payload.DueDate != "" {
		t, err := time.Parse(time.RFC3339, payload.DueDate)
		if err == nil {
			parsed = &t
		}
	}

	task := &models.Task{
		UserID:      userID,
		CategoryID:  payload.CategoryID,
		Title:       payload.Title,
		Description: payload.Description,
		Status:      payload.Status,
		Priority:    payload.Priority,
		DueDate:     parsed,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := h.Repo.CreateTask(r.Context(), task); err != nil {
		h.Logger.Error(err.Error())
		utils.ErrorJSON(w, err, http.StatusInternalServerError)
		return
	}

	utils.WriteJSON(w, http.StatusCreated, task)
}

func (h *Handler) GetTasks(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)

	page := utils.ReadInt(r.URL.Query(), "page", 1)
	pageSize := utils.ReadInt(r.URL.Query(), "page_size", 10)

	filters := models.Filters{
		Page:     page,
		PageSize: pageSize,
	}

	tasks, metadata, err := h.Repo.GetTasks(r.Context(), userID, filters)
	if err != nil {
		h.Logger.Error(err.Error())
		utils.ErrorJSON(w, err, http.StatusInternalServerError)
		return
	}

	utils.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"tasks":    tasks,
		"metadata": metadata,
	})
}

func (h *Handler) GetTaskByID(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)

	taskID := chi.URLParam(r, "id")
	if taskID == "" {
		utils.ErrorJSON(w, errors.New("missing task ID"))
		return
	}

	var task *models.Task

	task, err := h.Repo.GetTaskByID(r.Context(), taskID, userID)
	if err != nil {
		h.Logger.Error(err.Error())
		utils.ErrorJSON(w, err, http.StatusInternalServerError)
		return
	}

	utils.WriteJSON(w, http.StatusOK, task)
}

func (h *Handler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)

	taskID := chi.URLParam(r, "id")
	if taskID == "" {
		utils.ErrorJSON(w, errors.New("missing task ID"))
		return
	}
	var payload struct {
		CategoryID  string `json:"category_id" validate:"required"`
		Title       string `json:"title" validate:"required"`
		Description string `json:"description"`
		Status      string `json:"status" validate:"required,oneof=pending in-progress completed"`
		Priority    string `json:"priority" validate:"required,oneof=low medium high"`
		DueDate     string `json:"due_date"`
	}

	if err := utils.ReadJSON(w, r, &payload); err != nil {
		utils.ErrorJSON(w, err)
		return
	}

	if err := utils.Validate(&payload); err != nil {
		utils.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	var parsed *time.Time
	if payload.DueDate != "" {
		t, err := time.Parse(time.RFC3339, payload.DueDate)
		if err == nil {
			parsed = &t
		}
	}

	task := &models.Task{
		ID:          taskID,
		UserID:      userID,
		CategoryID:  payload.CategoryID,
		Title:       payload.Title,
		Description: payload.Description,
		Status:      payload.Status,
		Priority:    payload.Priority,
		DueDate:     parsed,
		UpdatedAt:   time.Now(),
	}

	if err := h.Repo.UpdateTask(r.Context(), task); err != nil {
		h.Logger.Error(err.Error())
		utils.ErrorJSON(w, err, http.StatusInternalServerError)
		return
	}

	utils.WriteJSON(w, http.StatusOK, map[string]string{"message": "task updated"})
}

func (h *Handler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)
	taskID := chi.URLParam(r, "id")

	if taskID == "" {
		utils.ErrorJSON(w, errors.New("missing task ID"))
		return
	}

	if err := h.Repo.DeleteTask(r.Context(), taskID, userID); err != nil {
		h.Logger.Error(err.Error())
		utils.ErrorJSON(w, err, http.StatusInternalServerError)
		return
	}

	utils.WriteJSON(w, http.StatusOK, map[string]string{"message": "task deleted"})
}
