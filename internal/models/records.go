package models

import (
	"time"
)

type Records struct {
	Event     string    `json:"event"`
	Operation string    `json:"operation"`
	ImageId   string    `json:"imageid"`
	ImageName string    `json:"imagename"`
	Time      time.Time `json:"time"`
}
