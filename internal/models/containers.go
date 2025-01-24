package models

import (
	"fmt"
	"time"
)

type Qeue struct {
	Name string    // Name of the container
	ID   string    // Full ID of the container
	Time time.Time // Time when the container was created or modified
}

var Items []Qeue

func (q *Qeue) Save() {
	fmt.Print(*q)
	Items = append(Items, *q)

}
