package db

import (
	"context"
	"database/sql"
	_ "modernc.org/sqlite"
)

type ProjectRepository struct{ db *sql.DB }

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

func initializeSchema(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS projects(
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		location TEXT NOT NULL,
		name TEXT NOT NULL,
		description TEXT NOT NULL,
		created DATETIME DEFAULT CURRENT TIMESTAMP
	);
	`
	_, err := db.Exec(schema)
	return err
}

func NewProjectRepository(path string) (*ProjectRepository, error) {
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if err := conn.Ping(); err != nil {
		conn.Close()
		return nil, err
	}
	initializeSchema(conn)
	return &ProjectRepository{db: conn}, nil
}

func (r *ProjectRepository) Close() error {
	return r.db.Close()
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
