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
	if _, err := db.Exec(schema); err != nil {
		return err
	}

	_, err := db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS projects_location_unique ON projects(location)`)
	return err
}

type Project struct {
	ID       int64
	Location string
	Name     string
	Desc     string
	Created  string
	Exists   bool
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
		ON CONFLICT(location) DO NOTHING
		RETURNING id, location, name, description, created
	`
	err := r.db.QueryRowContext(
		ctx,
		query,
		project.Location,
		project.Name,
		project.Desc,
	).Scan(
		&project.ID,
		&project.Location,
		&project.Name,
		&project.Desc,
		&project.Created,
	)
	if err == nil {
		return project, nil
	}
	if err != sql.ErrNoRows {
		return nil, err
	}

	existingProject := &Project{}
	err = r.db.QueryRowContext(
		ctx,
		`SELECT id, location, name, description, created FROM projects WHERE location = ?`,
		project.Location,
	).Scan(
		&existingProject.ID,
		&existingProject.Location,
		&existingProject.Name,
		&existingProject.Desc,
		&existingProject.Created,
	)
	if err != nil {
		return nil, err
	}

	return existingProject, nil
}

func (r *ProjectRepository) UpdateProject(ctx context.Context, project *Project) (*Project, error) {
	updatedProject := &Project{}
	err := r.db.QueryRowContext(
		ctx,
		`UPDATE projects SET location = ?, name = ?, description = ? WHERE id = ? RETURNING id, location, name, description, created`,
		project.Location,
		project.Name,
		project.Desc,
		project.ID,
	).Scan(
		&updatedProject.ID,
		&updatedProject.Location,
		&updatedProject.Name,
		&updatedProject.Desc,
		&updatedProject.Created,
	)
	if err != nil {
		return nil, err
	}

	return updatedProject, nil
}

func (r *ProjectRepository) DeleteProjectRecord(ctx context.Context, project *Project) (*Project, error) {
	deletedProject := &Project{}
	err := r.db.QueryRowContext(
		ctx,
		`DELETE FROM projects WHERE id = ? RETURNING id, location, name, description, created`,
		project.ID,
	).Scan(
		&deletedProject.ID,
		&deletedProject.Location,
		&deletedProject.Name,
		&deletedProject.Desc,
		&deletedProject.Created,
	)
	if err != nil {
		return nil, err
	}

	return deletedProject, nil
}
