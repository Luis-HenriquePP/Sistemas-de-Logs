package models

import "time"

type Site struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	URL       string    `json:"url"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
}

type SiteCheck struct {
	SiteID       int
	StatusCode   int
	ResponseTime int64
	Success      bool
	ErrorMessage string
}
