package service

import (
	"errors"
	"hilltalk/backend/internal/repository"
)

var (
	ErrValidation   = errors.New("validation failed")
	ErrUnauthorized = errors.New("authentication required")
	ErrForbidden    = errors.New("operation forbidden")
)

type Service struct {
	data     repository.DataStore
	sessions repository.SessionStore
	cache    repository.CacheStore
	semester string
}

func New(data repository.DataStore, sessions repository.SessionStore, cache repository.CacheStore, semester ...string) *Service {
	current := "2026-2027-1"
	if len(semester) > 0 && semester[0] != "" {
		current = semester[0]
	}
	return &Service{data: data, sessions: sessions, cache: cache, semester: current}
}

func (s *Service) Data() repository.DataStore        { return s.data }
func (s *Service) Sessions() repository.SessionStore { return s.sessions }
func (s *Service) Cache() repository.CacheStore      { return s.cache }
