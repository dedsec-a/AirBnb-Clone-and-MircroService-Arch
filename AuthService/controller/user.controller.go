package controller

import (
	"AuthinGo/service"
	"fmt"
	"net/http"
)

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
	uc.UsereService.CreateUser()
	w.Write([]byte("User Creation Endpoint here"))

}