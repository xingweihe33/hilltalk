package service

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"hilltalk/backend/internal/model"
	"hilltalk/backend/internal/repository"
	"strconv"
	"strings"
	"time"
)

const passwordIterations = 120000

func (s *Service) Register(ctx context.Context, username, password, nickname string, ttl time.Duration) (string, model.User, error) {
	username, nickname = strings.TrimSpace(username), strings.TrimSpace(nickname)
	if len(username) < 3 || len(username) > 32 || len(password) < 12 || len(password) > 128 || len(nickname) < 1 || len(nickname) > 24 || password == username {
		return "", model.User{}, ErrValidation
	}
	hash, err := hashPassword(password)
	if err != nil {
		return "", model.User{}, err
	}
	avatar := []rune(nickname)[0:1]
	user, err := s.data.CreateUser(ctx, model.User{Username: username, PasswordHash: hash, Nickname: nickname, Avatar: string(avatar), Role: "user", CreatedAt: time.Now()}, model.Privacy{})
	if err != nil {
		return "", model.User{}, err
	}
	token, err := s.newSession(ctx, user.ID, ttl)
	return token, user, err
}

func (s *Service) ChangePassword(ctx context.Context, userID int64, currentPassword, newPassword string) error {
	user, err := s.data.GetUser(ctx, userID)
	if err != nil || !verifyPassword(currentPassword, user.PasswordHash) {
		return ErrUnauthorized
	}
	if len(newPassword) < 12 || len(newPassword) > 128 || newPassword == user.Username || currentPassword == newPassword {
		return ErrValidation
	}
	hash, err := hashPassword(newPassword)
	if err != nil {
		return err
	}
	if err = s.data.UpdatePassword(ctx, userID, hash); err != nil {
		return err
	}
	return s.sessions.DeleteUserSessions(ctx, userID)
}

func (s *Service) Login(ctx context.Context, username, password string, ttl time.Duration) (string, model.User, error) {
	user, err := s.data.FindUserByUsername(ctx, strings.TrimSpace(username))
	if err != nil || !verifyPassword(password, user.PasswordHash) {
		return "", model.User{}, ErrUnauthorized
	}
	token, err := s.newSession(ctx, user.ID, ttl)
	return token, user, err
}

func (s *Service) newSession(ctx context.Context, userID int64, ttl time.Duration) (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	if err := s.sessions.CreateSession(ctx, token, userID, time.Now().Add(ttl)); err != nil {
		return "", err
	}
	return token, nil
}

func hashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := pbkdf2SHA256([]byte(password), salt, passwordIterations, 32)
	return fmt.Sprintf("pbkdf2_sha256$%d$%s$%s", passwordIterations, base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(key)), nil
}

func verifyPassword(password, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 4 || parts[0] != "pbkdf2_sha256" {
		return false
	}
	iterations, err := strconv.Atoi(parts[1])
	if err != nil || iterations < 10000 {
		return false
	}
	salt, err1 := base64.RawStdEncoding.DecodeString(parts[2])
	expected, err2 := base64.RawStdEncoding.DecodeString(parts[3])
	if err1 != nil || err2 != nil {
		return false
	}
	actual := pbkdf2SHA256([]byte(password), salt, iterations, len(expected))
	return subtle.ConstantTimeCompare(actual, expected) == 1
}

func pbkdf2SHA256(password, salt []byte, iterations, keyLen int) []byte {
	result := make([]byte, 0, keyLen)
	for block := uint32(1); len(result) < keyLen; block++ {
		counter := []byte{byte(block >> 24), byte(block >> 16), byte(block >> 8), byte(block)}
		mac := hmac.New(sha256.New, password)
		mac.Write(salt)
		mac.Write(counter)
		u := mac.Sum(nil)
		t := append([]byte(nil), u...)
		for i := 1; i < iterations; i++ {
			mac = hmac.New(sha256.New, password)
			mac.Write(u)
			u = mac.Sum(nil)
			for j := range t {
				t[j] ^= u[j]
			}
		}
		result = append(result, t...)
	}
	return result[:keyLen]
}

func IsConflict(err error) bool { return errors.Is(err, repository.ErrConflict) }
