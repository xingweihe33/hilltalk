package model

import "time"

type User struct {
	ID           int64     `json:"id"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"`
	Nickname     string    `json:"nickname"`
	Avatar       string    `json:"avatar"`
	College      string    `json:"college"`
	Major        string    `json:"major"`
	Grade        string    `json:"grade"`
	Bio          string    `json:"bio"`
	StudentNo    *string   `json:"-"`
	CASSubject   *string   `json:"-"`
	Role         string    `json:"role"`
	Demo         bool      `json:"-"`
	CreatedAt    time.Time `json:"createdAt"`
}

type Privacy struct {
	College bool `json:"college"`
	Major   bool `json:"major"`
	Grade   bool `json:"grade"`
}

type UserStats struct {
	Posts     int `json:"posts"`
	Reviews   int `json:"reviews"`
	Likes     int `json:"likes"`
	Following int `json:"following"`
}

type PublicProfile struct {
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
	College  string `json:"college"`
	Major    string `json:"major"`
	Grade    string `json:"grade"`
	Bio      string `json:"bio"`
}

type Me struct {
	Profile       PublicProfile `json:"profile"`
	Privacy       Privacy       `json:"privacy"`
	Stats         UserStats     `json:"stats"`
	Notifications int           `json:"notifications"`
	Role          string        `json:"role"`
}
