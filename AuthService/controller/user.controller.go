package controller

import (
	"AuthinGo/service"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type createUserResponse struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type UserController struct {
	// it should have a userService 
	UsereService service.UserService // this has the access to the user Serivice
}


// constructor to create a new userService
func NewUserContoller(_userService service.UserService) *UserController{
	return &UserController{
		UsereService: _userService,
	}

}

func (uc *UserController) GetUserByID(w http.ResponseWriter , r *http.Request){
	fmt.Println("Register User is called")
	uc.UsereService.GetUserByID()
	w.Write([]byte("User Fetching endpoint Done"))

}

func (uc *UserController) CreateUser(w http.ResponseWriter , r *http.Request){
	// this is where the flow will be taken care off 
	fmt.Println("Creating the User this is going to call the create User Service")
	user, err := uc.UsereService.CreateUser()
	if err != nil {
		log.Printf("CreateUser failed: %v", err)
		http.Error(w, "could not create user", http.StatusInternalServerError)
		return
	}
	if user == nil {
		log.Printf("CreateUser returned no user without an error")
		http.Error(w, "could not create user", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(createUserResponse{
		ID:       user.Id,
		Username: user.Username,
		Email:    user.Email,
		Password : user.Passowrd,
	}); err != nil {
		log.Printf("failed to write create user response: %v", err)
	}
}