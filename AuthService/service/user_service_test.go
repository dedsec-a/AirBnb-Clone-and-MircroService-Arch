package service

import (
	"errors"
	"testing"

	"AuthinGo/models"
)

type testUserRepository struct {
	createErr error
}

func (r testUserRepository) GetUserByID() error {
	return nil
}

func (r testUserRepository) Create(string, string, string) (*models.User, error) {
	return &models.User{Id: 7, Username: "testUser", Email: "user@example.com"}, r.createErr
}

func (r testUserRepository) GetAll() error {
	return nil
}

func (r testUserRepository) DeleteById(int64) error {
	return nil
}

func TestCreateUserReturnsRepositoryError(t *testing.T) {
	repositoryErr := errors.New("users table does not exist")
	userService := NewUSerService(testUserRepository{createErr: repositoryErr})

	_, err := userService.CreateUser()
	if !errors.Is(err, repositoryErr) {
		t.Fatalf("CreateUser() error = %v, want wrapped %v", err, repositoryErr)
	}
}

func TestCreateUserReturnsCreatedUser(t *testing.T) {
	userService := NewUSerService(testUserRepository{})

	user, err := userService.CreateUser()
	if err != nil {
		t.Fatalf("CreateUser() error = %v", err)
	}
	if user == nil || user.Id != 7 || user.Username != "testUser" || user.Email != "user@example.com" {
		t.Fatalf("CreateUser() user = %#v, want created user", user)
	}
}
