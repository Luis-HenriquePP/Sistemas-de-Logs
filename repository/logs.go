package repository

import (
    "database/sql"
    "time"

    "sistemas-de-logs/models"
)

type LogRepository struct { db *sql.DB }

func NewLogRepository(db *sql.DB) *LogRepository { return &LogRepository{db: db} }

func (r *LogRepository) Create(data models.CreateLogRequest) (models.Log, error) {
    var item models.Log
    err := r.db.QueryRow(`
        INSERT INTO logs (level, service, message, timestamp)
        VALUES ($1, $2, $3, $4)
        RETURNING id, level, service, message, timestamp
    `, data.Level, data.Service, data.Message, time.Now().UTC()).Scan(
        &item.ID, &item.Level, &item.Service, &item.Message, &item.Timestamp,
    )
    return item, err
}

func (r *LogRepository) FindAll() ([]models.Log, error) {
    rows, err := r.db.Query(`
        SELECT id, level, service, message, timestamp
        FROM logs ORDER BY id DESC
    `)
    if err != nil { return nil, err }
    defer rows.Close()

    logs := []models.Log{}
    for rows.Next() {
        var item models.Log
        if err := rows.Scan(&item.ID, &item.Level, &item.Service, &item.Message, &item.Timestamp); err != nil {
            return nil, err
        }
        logs = append(logs, item)
    }
    return logs, rows.Err()
}

func (r *LogRepository) FindByID(id int) (models.Log, error) {
    var item models.Log
    err := r.db.QueryRow(`
        SELECT id, level, service, message, timestamp
        FROM logs WHERE id = $1
    `, id).Scan(&item.ID, &item.Level, &item.Service, &item.Message, &item.Timestamp)
    return item, err
}

func (r *LogRepository) Delete(id int) error {
    result, err := r.db.Exec(`DELETE FROM logs WHERE id = $1`, id)
    if err != nil { return err }
    n, err := result.RowsAffected()
    if err != nil { return err }
    if n == 0 { return sql.ErrNoRows }
    return nil
}
