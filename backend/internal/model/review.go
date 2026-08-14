package model

import "time"

type ReviewObject struct {
	ID      int64              `json:"id"`
	Type    string             `json:"type,omitempty"`
	Name    string             `json:"name"`
	Sub     string             `json:"sub"`
	Score   float64            `json:"score"`
	Count   int                `json:"count"`
	Badges  []string           `json:"badges"`
	Metrics map[string]float64 `json:"metrics"`
	Demo    bool               `json:"demo,omitempty"`
}

type Review struct {
	ID          int64              `json:"id"`
	ObjectID    int64              `json:"objectId"`
	Author      string             `json:"author"`
	AuthorID    int64              `json:"-"`
	Score       float64            `json:"score"`
	Metrics     map[string]float64 `json:"metrics,omitempty"`
	Content     string             `json:"content"`
	Images      []string           `json:"images,omitempty"`
	Likes       int                `json:"likes"`
	Valid       bool               `json:"valid"`
	ReviewState string             `json:"status"`
	Semester    string             `json:"semester,omitempty"`
	CreatedAt   time.Time          `json:"createdAt"`
}

type Nomination struct {
	ID        int64     `json:"id"`
	Type      string    `json:"type"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Status    string    `json:"status"`
	UserID    int64     `json:"-"`
	CreatedAt time.Time `json:"createdAt"`
}
