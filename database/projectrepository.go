package database

import (
	"context"
	"database/sql"
)

type ProjectRepository struct{ db *sql.DB }

func InitializeProjectSchema(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS projects(
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		location TEXT NOT NULL,
		name TEXT NOT NULL,
		description TEXT NOT NULL,
		created DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	`
	_, err := db.Exec(schema)
	return err
}

type Project struct {
	ID       int64
	Location string
	Name     string
	Desc     string
	Created  string
}

func (p *Project) FilterValue() string {
	return p.Name
}

func (p *Project) Title() string {
	return p.Name
}

func (p *Project) Description() string {
	return p.Desc
}

func NewProjectRepository(db *sql.DB) *ProjectRepository {
	return &ProjectRepository{db: db}
}

func (r *ProjectRepository) List(ctx context.Context) ([]*Project, error) {
	query := `SELECT id, location, name, description, created FROM projects ORDER BY created`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var projects []*Project
	for rows.Next() {
		project := &Project{}
		err := rows.Scan(
			&project.ID,
			&project.Location,
			&project.Name,
			&project.Desc,
			&project.Created,
		)
		if err != nil {
			return nil, err
		}
		projects = append(projects, project)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return projects, nil
}

func (r *ProjectRepository) CreateProject(ctx context.Context, project *Project) (*Project, error) {
	query := `
		INSERT INTO projects (location, name, description)
		VALUES (?, ?, ?)
		RETURNING id, created
	`
	err := r.db.QueryRowContext(
		ctx,
		query,
		project.Location,
		project.Name,
		project.Desc,
	).Scan(&project.ID, &project.Created)
	if err != nil {
		return nil, err
	}

	return project, nil
}
