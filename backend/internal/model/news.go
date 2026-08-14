package model

import "time"

type News struct {
	ID        int64     `json:"id"`
	Type      string    `json:"type"`
	Title     string    `json:"title"`
	Source    string    `json:"source"`
	Date      string    `json:"date"`
	Hot       bool      `json:"hot,omitempty"`
	Summary   string    `json:"summary"`
	URL       string    `json:"url,omitempty"`
	Demo      bool      `json:"demo,omitempty"`
	CreatedAt time.Time `json:"createdAt,omitempty"`
}
