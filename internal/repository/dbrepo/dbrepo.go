package dbrepo

import (
	"context"
	"database/sql"
	"time"

	"task-managements-system/internal/config"
	"task-managements-system/internal/models"
	"task-managements-system/internal/repository"
)

type postgresDBRepo struct {
	App *config.Config
	DB  *sql.DB
}

func NewPostgresRepo(conn *sql.DB, app *config.Config) repository.DatabaseRepo {
	return &postgresDBRepo{
		App: app,
		DB:  conn,
	}
}

const dbTimeout = time.Second * 3

func (m *postgresDBRepo) CreateUser(ctx context.Context, user *models.User) error {
	stmt := `
		insert into users 
			(email, password_hash, name, created_at, updated_at)
		Values
			($1, $2, $3, $4, $5) returning id
	`
	var newID string
	err := m.DB.QueryRowContext(ctx, stmt,
		user.Email,
		user.PasswordHash,
		user.Name,
		user.CreatedAt,
		user.UpdatedAt,
	).Scan(&newID)
	if err != nil {
		return err
	}
	user.ID = newID
	return nil
}

func (m *postgresDBRepo) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	query := `
		select 
			id, email, password_hash, name, created_at, updated_at
		from
			users
		where 
			email = $1
	`
	var user models.User
	row := m.DB.QueryRowContext(ctx, query, email)

	err := row.Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.Name,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (m *postgresDBRepo) GetUserByID(ctx context.Context, id string) (*models.User, error) {
	query := `
		select 
			id, email, password_hash, name, created_at, updated_at
		from
			users
		where 
			id = $1
	`
	var user models.User
	row := m.DB.QueryRowContext(ctx, query, id)

	err := row.Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.Name,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (m *postgresDBRepo) CreateCategory(ctx context.Context, category *models.Category) error {
	stmt := `
		insert into categories 
			( user_id, name, color, created_at, updated_at)
		values
			($1, $2, $3, $4, $5) returning id 
	`

	var newID string
	err := m.DB.QueryRowContext(ctx, stmt,
		category.UserID,
		category.Name,
		category.Color,
		category.CreatedAt,
		category.UpdatedAt,
	).Scan(&newID)
	if err != nil {
		return err
	}

	category.ID = newID
	return nil
}

func (m *postgresDBRepo) GetCategory(ctx context.Context, userID string) ([]*models.Category, error) {
	query := `
		select 
			id, user_id, name, color, created_at, updated_at
		from 
			categories
		where user_id = $1
	`
	rows, err := m.DB.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []*models.Category
	for rows.Next() {
		var c models.Category
		err := rows.Scan(
			&c.ID,
			&c.UserID,
			&c.Name,
			&c.Color,
			&c.CreatedAt,
			&c.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		categories = append(categories, &c)
	}
	return categories, nil
}

func (m *postgresDBRepo) UpdateCategory(ctx context.Context, category *models.Category) error {
	stmt := `
		update categories
		set name = $1, color = $2, updated_at = $3
		where id = $4 and user_id = $5
	`

	_, err := m.DB.ExecContext(ctx, stmt,
		category.Name,
		category.Color,
		category.UpdatedAt,
		category.ID,
		category.UserID)
	return err
}

func (m *postgresDBRepo) DeleteCategory(ctx context.Context, id string, userID string) error {
	stmt := `
		delete from categories where id = $1 and user_id = $2
	`
	_, err := m.DB.ExecContext(ctx, stmt, id, userID)
	return err
}

func (m *postgresDBRepo) GetCategoryByID(ctx context.Context, id string, userID string) (*models.Category, error) {
	query := `
		select id, user_id, name, color, created_at, updated_at
		from categories
		where id = $1 and user_id = $2
	`

	var c models.Category
	err := m.DB.QueryRowContext(ctx, query, id, userID).Scan(
		&c.ID,
		&c.UserID,
		&c.Name,
		&c.Color,
		&c.CreatedAt,
		&c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (m *postgresDBRepo) CreateTask(ctx context.Context, task *models.Task) error {
	stmt := `
		insert into tasks 
			( user_id, category_id, title, description, status, priority, due_date, created_at, updated_at)
		values
			($1, $2, $3, $4, $5, $6, $7, $8, $9) returning id 
	`

	var newID string
	err := m.DB.QueryRowContext(ctx, stmt,
		task.UserID,
		task.CategoryID,
		task.Title,
		task.Description,
		task.Status,
		task.Priority,
		task.DueDate,
		task.CreatedAt,
		task.UpdatedAt,
	).Scan(&newID)
	if err != nil {
		return err
	}

	task.ID = newID
	return nil
}

func (m *postgresDBRepo) GetTasks(ctx context.Context, userID string, filters models.Filters) ([]*models.Task, models.Metadata, error) {
	// 1. Get total count
	var totalRecords int
	countQuery := `select count(*) from tasks where user_id = $1`
	err := m.DB.QueryRowContext(ctx, countQuery, userID).Scan(&totalRecords)
	if err != nil {
		return nil, models.Metadata{}, err
	}

	// 2. Get paginated data
	query := `
		select 
			id, user_id, category_id, title, description, status, priority, due_date, created_at, updated_at
		from 
			tasks
		where user_id = $1
		limit $2 offset $3
	`
	rows, err := m.DB.QueryContext(ctx, query, userID, filters.Limit(), filters.Offset())
	if err != nil {
		return nil, models.Metadata{}, err
	}
	defer rows.Close()

	var tasks []*models.Task
	for rows.Next() {
		var t models.Task
		err := rows.Scan(
			&t.ID,
			&t.UserID,
			&t.CategoryID,
			&t.Title,
			&t.Description,
			&t.Status,
			&t.Priority,
			&t.DueDate,
			&t.CreatedAt,
			&t.UpdatedAt,
		)
		if err != nil {
			return nil, models.Metadata{}, err
		}
		tasks = append(tasks, &t)
	}

	metadata := models.CalculateMetadata(totalRecords, filters.Page, filters.PageSize)

	return tasks, metadata, nil
}

func (m *postgresDBRepo) GetTaskByID(ctx context.Context, id string, userID string) (*models.Task, error) {
	query := `
		select id, user_id, category_id, title, description, status, priority, due_date, created_at, updated_at
		from tasks
		where id = $1 and user_id = $2
	`

	var t models.Task
	err := m.DB.QueryRowContext(ctx, query, id, userID).Scan(
		&t.ID,
		&t.UserID,
		&t.CategoryID,
		&t.Title,
		&t.Description,
		&t.Status,
		&t.Priority,
		&t.DueDate,
		&t.CreatedAt,
		&t.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (m *postgresDBRepo) DeleteTask(ctx context.Context, id string, userID string) error {
	stmt := `
		delete from tasks where id = $1 and user_id = $2
	`
	_, err := m.DB.ExecContext(ctx, stmt, id, userID)
	return err
}

func (m *postgresDBRepo) UpdateTask(ctx context.Context, task *models.Task) error {
	stmt := `
		update tasks
		set category_id = $1, title = $2, description = $3, status = $4, priority = $5,
		due_date = $6, updated_at = $7
		where id = $8 and user_id = $9
	`

	_, err := m.DB.ExecContext(ctx, stmt,
		task.CategoryID,
		task.Title,
		task.Description,
		task.Status,
		task.Priority,
		task.DueDate,
		task.UpdatedAt,
		task.ID,
		task.UserID,
	)
	return err
}
