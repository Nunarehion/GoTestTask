package utils

import (
	"errors"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

func HashPass(pass string) []byte {
	res, _ := bcrypt.GenerateFromPassword([]byte(pass), 4)
	return res
}

func ValidateEmail(email string) error {
	if !strings.Contains(email, "@") {
		return errors.New("invalid email format")
	}
	return nil
}
