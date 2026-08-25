package models

import "time"

type Log struct {
    ID        int       `json:"id"`
    Level     string    `json:"level"`
    Service   string    `json:"service"`
    Message   string    `json:"message"`
    Timestamp time.Time `json:"timestamp"`
}

type CreateLogRequest struct {
    Level   string `json:"level"`
    Service string `json:"service"`
    Message string `json:"message"`
}
