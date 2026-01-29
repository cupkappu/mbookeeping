package models

import "time"

type Tenant struct {
	ID        string    `json:"id" ch:"id"`
	Name      string    `json:"name" ch:"name"`
	CreatedAt time.Time `json:"createdAt" ch:"created_at"`
	UpdatedAt time.Time `json:"updatedAt" ch:"updated_at"`
}
