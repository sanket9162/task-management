package dbrepo

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"task-managements-system/internal/models"
	"task-managements-system/internal/repository"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/ory/dockertest/v3"

	"github.com/ory/dockertest/v3/docker"
)

var (
	host     = "localhost"
	user     = "postgres"
	password = "postgres"
	dbName   = "user_test"
	port     = "5435"
	dsn      = "host=%s port=%s user=%s password=%s dbname=%s sslmode=disable timezone=UTC connect_timeout=5"
)

var resource *dockertest.Resource
var pool *dockertest.Pool
var testDB *sql.DB
var testRepo repository.DatabaseRepo

func TestMain(m *testing.M) {

	// connect to docker; fail if docker not running
	p, err := dockertest.NewPool("")
	if err != nil {
		log.Printf("could not connect to docker, is it running? %s", err)
	}

	pool = p

	// set up our docker options, specifying the image and so forth
	opts := dockertest.RunOptions{
		Repository: "postgres",
		Tag:        "14.5",
		Env: []string{
			"POSTGRES_USER=" + user,
			"POSTGRES_PASSWORD=" + password,
			"POSTGRES_DB=" + dbName,
		},
		ExposedPorts: []string{"5432"},
		PortBindings: map[docker.Port][]docker.PortBinding{
			"5432": {
				{HostIP: "0.0.0.0", HostPort: port},
			},
		},
	}

	// get a resource (docker image)
	resource, err = pool.RunWithOptions(&opts)
	if err != nil {
		_ = pool.Purge(resource)
		log.Printf("could not start resource: %s", err)
	}

	// start the image and wait until it's ready
	if err := pool.Retry(func() error {
		var err error
		testDB, err = sql.Open("pgx", fmt.Sprintf(dsn, host, port, user, password, dbName))
		if err != nil {
			log.Println("Error:", err)
			return err
		}
		return testDB.Ping()
	}); err != nil {
		_ = pool.Purge(resource)
		log.Printf("could not connect to database: %s", err)
	}

	// populate the database with empty tables
	err = createTables()
	if err != nil {
		log.Printf("error creating tables %s", err)
		return
	}

	testRepo = &postgresDBRepo{DB: testDB}

	code := m.Run()

	//clean up
	if err := pool.Purge(resource); err != nil {
		log.Fatalf("could not purge resourse: %s", err)
	}

	os.Exit(code)
}

func createTables() error {
	schema, err := os.ReadFile("./../../../migrations/20251203121348_create_tables.postgres.up.sql")
	if err != nil {
		fmt.Println(err)
		return err
	}

	_, err = testDB.Exec(string(schema))
	if err != nil {
		return err
	}
	return nil
}

func Test_pingDB(t *testing.T) {
	err := testDB.Ping()
	if err != nil {
		t.Errorf("can't ping database")
	}
}

func TestCreateUser(t *testing.T) {
	user := &models.User{
		Email:        "integration_test@example.com",
		Name:         "Integration User",
		PasswordHash: "hashedpassword",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	err := testRepo.CreateUser(context.Background(), user)
	// 3. Assert: Check for errors and verify ID was generated
	if err != nil {
		t.Errorf("failed to create user: %v", err)
	}
	if user.ID == "" {
		t.Error("expected user ID to be set after creation")
	}
}

func TestGetUserByEmail(t *testing.T) {
	// 1. Arrange: Create a user to find
	email := "find_me@example.com"
	user := &models.User{
		Email:        email,
		Name:         "Search Target",
		PasswordHash: "secret",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	_ = testRepo.CreateUser(context.Background(), user)
	// 2. Act (Positive Case): Find existing user
	foundUser, err := testRepo.GetUserByEmail(context.Background(), email)
	if err != nil {
		t.Errorf("failed to get user by email: %v", err)
	}
	if foundUser.ID != user.ID {
		t.Errorf("expected found user ID %s, got %s", user.ID, foundUser.ID)
	}
	// 3. Act (Negative Case): Find non-existent user
	_, err = testRepo.GetUserByEmail(context.Background(), "does_not_exist@example.com")
	if err == nil {
		t.Error("expected error when getting non-existent user, got nil")
	}
}

func TestGetUserByID(t *testing.T) {
	// 1. Arrange
	email := "get_by_id@example.com"
	user := &models.User{
		Email:        email,
		Name:         "ID Target",
		PasswordHash: "secret",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	_ = testRepo.CreateUser(context.Background(), user)

	// 2. Act
	foundUser, err := testRepo.GetUserByID(context.Background(), user.ID)

	// 3. Assert
	if err != nil {
		t.Errorf("failed to get user by ID: %v", err)
	}
	if foundUser.Email != email {
		t.Errorf("expected email %s, got %s", email, foundUser.Email)
	}
}

func TestCreateCategory(t *testing.T) {
	// Arrange
	user := createRandomUser(t)
	category := &models.Category{
		UserID:    user.ID,
		Name:      "Test Category",
		Color:     "#ffffff",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Act
	err := testRepo.CreateCategory(context.Background(), category)

	// Assert
	if err != nil {
		t.Errorf("failed to create category: %v", err)
	}
	if category.ID == "" {
		t.Error("expected category ID to be populated")
	}
}

func TestGetCategory(t *testing.T) {
	// Arrange
	user := createRandomUser(t)
	_ = createRandomCategory(t, user)
	_ = createRandomCategory(t, user)

	// Act
	categories, err := testRepo.GetCategory(context.Background(), user.ID)

	// Assert
	if err != nil {
		t.Errorf("failed to get categories: %v", err)
	}
	if len(categories) != 2 {
		t.Errorf("expected 2 categories, got %d", len(categories))
	}
}

func TestGetCategoryByID(t *testing.T) {
	// Arrange
	user := createRandomUser(t)
	category := createRandomCategory(t, user)

	// Act
	foundCat, err := testRepo.GetCategoryByID(context.Background(), category.ID, user.ID)

	// Assert
	if err != nil {
		t.Errorf("failed to get category by ID: %v", err)
	}
	if foundCat.Name != category.Name {
		t.Errorf("expected name %s, got %s", category.Name, foundCat.Name)
	}
}

func TestUpdateCategory(t *testing.T) {
	// Arrange
	user := createRandomUser(t)
	category := createRandomCategory(t, user)

	category.Name = "Updated Name"
	category.Color = "#000000"

	// Act
	err := testRepo.UpdateCategory(context.Background(), category)

	// Assert
	if err != nil {
		t.Errorf("failed to update category: %v", err)
	}

	updatedCat, _ := testRepo.GetCategoryByID(context.Background(), category.ID, user.ID)
	if updatedCat.Name != "Updated Name" {
		t.Error("category name was not updated")
	}
}

func TestDeleteCategory(t *testing.T) {
	// Arrange
	user := createRandomUser(t)
	category := createRandomCategory(t, user)

	// Act
	err := testRepo.DeleteCategory(context.Background(), category.ID, user.ID)

	// Assert
	if err != nil {
		t.Errorf("failed to delete category: %v", err)
	}

	_, err = testRepo.GetCategoryByID(context.Background(), category.ID, user.ID)
	if err == nil {
		t.Error("expected error when getting deleted category, got nil")
	}
}

func TestCreateTask(t *testing.T) {
	// Arrange
	user := createRandomUser(t)
	category := createRandomCategory(t, user)
	now := time.Now()
	task := &models.Task{
		UserID:      user.ID,
		CategoryID:  category.ID,
		Title:       "Test Task",
		Description: "Desc",
		Status:      "pending",
		Priority:    "high",
		DueDate:     &now,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Act
	err := testRepo.CreateTask(context.Background(), task)

	// Assert
	if err != nil {
		t.Errorf("failed to create task: %v", err)
	}
	if task.ID == "" {
		t.Error("expected task ID to be populated")
	}
}

func TestGetTasks(t *testing.T) {
	// Arrange
	user := createRandomUser(t)
	category := createRandomCategory(t, user)
	_ = createRandomTask(t, user, category)
	_ = createRandomTask(t, user, category)

	filters := models.Filters{
		Page:     1,
		PageSize: 10,
	}

	// Act
	tasks, metadata, err := testRepo.GetTasks(context.Background(), user.ID, filters)

	// Assert
	if err != nil {
		t.Errorf("failed to get tasks: %v", err)
	}
	if len(tasks) != 2 {
		t.Errorf("expected 2 tasks, got %d", len(tasks))
	}
	if metadata.TotalRecords != 2 {
		t.Errorf("expected 2 total records, got %d", metadata.TotalRecords)
	}
}

func TestGetTaskByID(t *testing.T) {
	// Arrange
	user := createRandomUser(t)
	category := createRandomCategory(t, user)
	task := createRandomTask(t, user, category)

	// Act
	foundTask, err := testRepo.GetTaskByID(context.Background(), task.ID, user.ID)

	// Assert
	if err != nil {
		t.Errorf("failed to get task by ID: %v", err)
	}
	if foundTask.Title != task.Title {
		t.Errorf("expected title %s, got %s", task.Title, foundTask.Title)
	}
}

func TestUpdateTask(t *testing.T) {
	// Arrange
	user := createRandomUser(t)
	category := createRandomCategory(t, user)
	task := createRandomTask(t, user, category)

	task.Title = "Updated Task"
	task.Status = "completed"

	// Act
	err := testRepo.UpdateTask(context.Background(), task)

	// Assert
	if err != nil {
		t.Errorf("failed to update task: %v", err)
	}

	updatedTask, _ := testRepo.GetTaskByID(context.Background(), task.ID, user.ID)
	if updatedTask.Title != "Updated Task" {
		t.Error("task title was not updated")
	}
}

func TestDeleteTask(t *testing.T) {
	// Arrange
	user := createRandomUser(t)
	category := createRandomCategory(t, user)
	task := createRandomTask(t, user, category)

	// Act
	err := testRepo.DeleteTask(context.Background(), task.ID, user.ID)

	// Assert
	if err != nil {
		t.Errorf("failed to delete task: %v", err)
	}

	_, err = testRepo.GetTaskByID(context.Background(), task.ID, user.ID)
	if err == nil {
		t.Error("expected error when getting deleted task, got nil")
	}
}

// Helpers
func createRandomUser(t *testing.T) *models.User {
	user := &models.User{
		Email:        fmt.Sprintf("user_%d@example.com", time.Now().UnixNano()),
		Name:         "Random User",
		PasswordHash: "secret",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	if err := testRepo.CreateUser(context.Background(), user); err != nil {
		t.Fatalf("helper failed to create user: %v", err)
	}
	return user
}

func createRandomCategory(t *testing.T, user *models.User) *models.Category {
	category := &models.Category{
		UserID:    user.ID,
		Name:      fmt.Sprintf("Category %d", time.Now().UnixNano()),
		Color:     "#000000",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := testRepo.CreateCategory(context.Background(), category); err != nil {
		t.Fatalf("helper failed to create category: %v", err)
	}
	return category
}

func createRandomTask(t *testing.T, user *models.User, category *models.Category) *models.Task {
	now := time.Now()
	task := &models.Task{
		UserID:      user.ID,
		CategoryID:  category.ID,
		Title:       "Random Task",
		Description: "Desc",
		Status:      "pending",
		Priority:    "medium",
		DueDate:     &now,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	if err := testRepo.CreateTask(context.Background(), task); err != nil {
		t.Fatalf("helper failed to create task: %v", err)
	}
	return task
}
