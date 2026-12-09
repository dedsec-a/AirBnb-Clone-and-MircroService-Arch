package controller

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"AuthinGo/models"
)

type testUserService struct {
	createUser *models.User
	createErr  error
}

func (s testUserService) GetUserByID() error {
	return nil
}

func (s testUserService) CreateUser() (*models.User, error) {
	return s.createUser, s.createErr
}

func TestCreateUserResponseReflectsServiceResult(t *testing.T) {
	tests := []struct {
		name       string
		createUser *models.User
		createErr  error
		wantStatus int
	}{
		{name: "database error", createErr: errors.New("table does not exist"), wantStatus: http.StatusInternalServerError},
		{
			name: "created",
			createUser: &models.User{
				Id:       42,
				Username: "testUser",
				Email:    "user@example.com",
				Passowrd: "hashed-password",
			},
			wantStatus: http.StatusCreated,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			controller := NewUserContoller(testUserService{
				createUser: tt.createUser,
				createErr:  tt.createErr,
			})
			request := httptest.NewRequest(http.MethodPost, "/create", nil)
			response := httptest.NewRecorder()

			controller.CreateUser(response, request)

			if response.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", response.Code, tt.wantStatus)
			}

			if tt.wantStatus == http.StatusCreated {
				if got := response.Header().Get("Content-Type"); got != "application/json" {
					t.Fatalf("Content-Type = %q, want application/json", got)
				}

				var body map[string]any
				if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
					t.Fatalf("decode response body: %v", err)
				}
				if body["id"] != float64(42) || body["username"] != "testUser" || body["email"] != "user@example.com" {
					t.Fatalf("unexpected user response: %v", body)
				}
				if _, exists := body["password"]; exists {
					t.Fatalf("response must not include password: %v", body)
				}
			}
		})
	}
}
