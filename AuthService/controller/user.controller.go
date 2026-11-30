package controller

import (
	"AuthinGo/service"
	"fmt"
	"net/http"
)

type UserController struct {
	// it should have a userService 
	UsereService service.UserService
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