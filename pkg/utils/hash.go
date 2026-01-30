package utils

import (
	"golang.org/x/crypto/bcrypt"
)

type HashManager struct {
	saltRounds int
}

func NewHashManager(saltRounds int) *HashManager {
	return &HashManager{
		saltRounds: saltRounds,
	}
}

func (h *HashManager) HashPassword(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), h.saltRounds)
	if err != nil {
		return "", err
	}
	return string(hashedPassword), nil
}

func (h *HashManager) CheckPassword(hashedPassword, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}
