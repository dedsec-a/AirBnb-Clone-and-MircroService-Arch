package utils

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

func HashPassoword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hash), nil
}


func CheckHashedPassword(plainPassword  string , hashed_password string) bool{
	InvaildCostError := bcrypt.CompareHashAndPassword([]byte(plainPassword) , []byte(hashed_password))
	return  InvaildCostError == nil // this password is matching

}

func Validator()