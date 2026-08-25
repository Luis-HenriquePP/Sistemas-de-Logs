package monitor

import (
	"database/sql"
	"fmt"
	"net/http"
	"time"

	"sistemas-de-logs/models"
)

type Monitor struct {
	DB *sql.DB
}

func New(db *sql.DB) *Monitor {
	return &Monitor{
		DB: db,
	}
}

func (m *Monitor) Check(site models.Site) {
	start := time.Now()

	client := &http.Client{
		Timeout: 1 * time.Second,
	}

	req, err := http.NewRequest(
		http.MethodGet,
		site.URL,
		nil,
	)

	if err != nil {
		m.saveLog(
			site,
			0,
			0,
			"ERROR",
			err.Error(),
		)

		return
	}

	response, err := client.Do(req)

	responseTime := time.Since(start).Milliseconds()

	if err != nil {
		m.saveLog(
			site,
			0,
			responseTime,
			"ERROR",
			err.Error(),
		)

		return
	}

	defer response.Body.Close()

	level := "INFO"

	if response.StatusCode >= 400 &&
		response.StatusCode < 500 {
		level = "WARN"
	}

	if response.StatusCode >= 500 {
		level = "ERROR"
	}

	message := fmt.Sprintf(
		"Site %s respondeu com HTTP %d em %d ms",
		site.Name,
		response.StatusCode,
		responseTime,
	)

	m.saveLog(
		site,
		response.StatusCode,
		responseTime,
		level,
		message,
	)
}

func (m *Monitor) saveLog(
	site models.Site,
	statusCode int,
	responseTime int64,
	level string,
	message string,
) {
	_, err := m.DB.Exec(`
		INSERT INTO logs (
			site_id,
			level,
			service,
			message,
			timestamp
		)
		VALUES ($1, $2, $3, $4, $5)
	`,
		site.ID,
		level,
		"site-monitor",
		fmt.Sprintf(
			"[%s] %s | URL: %s | HTTP: %d | Tempo: %d ms",
			site.Name,
			message,
			site.URL,
			statusCode,
			responseTime,
		),
		time.Now(),
	)

	if err != nil {
		fmt.Println("Erro ao salvar log:", err)
	}
}