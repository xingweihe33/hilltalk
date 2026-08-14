package model

import "time"

type Post struct {
	ID        int64     `json:"id"`
	Official  bool      `json:"official,omitempty"`
	Demo      bool      `json:"demo,omitempty"`
	Channel   string    `json:"channel"`
	Title     string    `json:"title"`
	Excerpt   string    `json:"excerpt"`
	Content   string    `json:"content,omitempty"`
	Author    string    `json:"author"`
	AuthorID  int64     `json:"-"`
	Time      string    `json:"time"`
	Tags      []string  `json:"tags"`
	Likes     int       `json:"likes"`
	Comments  int       `json:"comments"`
	Liked     bool      `json:"liked"`
	Image     string    `json:"image,omitempty"`
	CreatedAt time.Time `json:"createdAt,omitempty"`
}

type CreatePost struct {
	Channel string   `json:"channel"`
	Title   string   `json:"title"`
	Content string   `json:"content"`
	Tags    []string `json:"tags"`
	Image   string   `json:"image"`
}
