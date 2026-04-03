package domain

import (
	"errors"
	"time"
)

// Comment доменная модель комментария.
type Comment struct {
	ID        int       `json:"id"`
	Body      string    `json:"body"`
	Depth     int       `json:"depth"`
	CreatedAt time.Time `json:"created_at"`
}

var (
	ErrNotFound      = errors.New("comment not found")
	ErrInvalidParent = errors.New("parent comment not found")
)
