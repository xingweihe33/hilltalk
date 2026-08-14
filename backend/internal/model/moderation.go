package model

import "time"

type Report struct {
	ID         int64     `json:"id"`
	ReporterID int64     `json:"reporterId"`
	Reporter   string    `json:"reporter"`
	TargetType string    `json:"targetType"`
	TargetID   int64     `json:"targetId"`
	Reason     string    `json:"reason"`
	Details    string    `json:"details"`
	Status     string    `json:"status"`
	HandledBy  *int64    `json:"handledBy,omitempty"`
	CreatedAt  time.Time `json:"createdAt"`
}

type ModerationAction struct {
	ID         int64     `json:"id"`
	AdminID    int64     `json:"adminId"`
	TargetType string    `json:"targetType"`
	TargetID   int64     `json:"targetId"`
	Action     string    `json:"action"`
	Reason     string    `json:"reason"`
	CreatedAt  time.Time `json:"createdAt"`
}
