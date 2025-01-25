package models

import (
	"time"
)

type Records struct {
	Event     string    `json:"event"`
	Operation string    `json:"operation"`
	Time      time.Time `json:"time"`
}
