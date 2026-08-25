package repository

import (
	"database/sql"

	"sistemas-de-logs/models"
)

type SiteRepository struct {
	DB *sql.DB
}

func NewSiteRepository(db *sql.DB) *SiteRepository {
	return &SiteRepository{DB: db}
}

func (r *SiteRepository) Create(site *models.Site) error {
	query := `
		INSERT INTO sites (name, url, active)
		VALUES ($1, $2, true)
		RETURNING id, created_at
	`

	return r.DB.QueryRow(
		query,
		site.Name,
		site.URL,
	).Scan(&site.ID, &site.CreatedAt)
}

func (r *SiteRepository) FindAll() ([]models.Site, error) {
	rows, err := r.DB.Query(`
		SELECT id, name, url, active, created_at
		FROM sites
		ORDER BY id DESC
	`)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var sites []models.Site

	for rows.Next() {
		var site models.Site

		err := rows.Scan(
			&site.ID,
			&site.Name,
			&site.URL,
			&site.Active,
			&site.CreatedAt,
		)

		if err != nil {
			return nil, err
		}

		sites = append(sites, site)
	}

	return sites, rows.Err()
}

func (r *SiteRepository) FindActive() ([]models.Site, error) {
	rows, err := r.DB.Query(`
		SELECT id, name, url, active, created_at
		FROM sites
		WHERE active = true
	`)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var sites []models.Site

	for rows.Next() {
		var site models.Site

		err := rows.Scan(
			&site.ID,
			&site.Name,
			&site.URL,
			&site.Active,
			&site.CreatedAt,
		)

		if err != nil {
			return nil, err
		}

		sites = append(sites, site)
	}

	return sites, rows.Err()
}

func (r *SiteRepository) Delete(id int) error {
	_, err := r.DB.Exec(`
		DELETE FROM sites
		WHERE id = $1
	`, id)

	return err
}
func (r *SiteRepository) Reset() error {
	_, err := r.DB.Exec(`
		TRUNCATE TABLE logs, sites
		RESTART IDENTITY
		CASCADE
	`)

	return err
}
