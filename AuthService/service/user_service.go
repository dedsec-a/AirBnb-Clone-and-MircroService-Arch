package service

import (
	db "AuthinGo/db/reposetries"
	"fmt"
)

type UserService interface {
	GetUserByID() error 
	CreateUser() error
}

type UserServiceImp struct {
	userRepo  db.UserRepository // this is depending on the interfacr rather than the concrete class 
}

func NewUSerService(_userRepo db.UserRepository) UserService {  // this function is a bit tricky to me
	
	return &UserServiceImp{
		userRepo: _userRepo,
	}
}

func (u *UserServiceImp) GetUserByID() error {
	fmt.Println("Creating the User in the User Service")
	 u.userRepo.GetUserByID() // this is calling the Db layer now
	return nil
}

func (u *UserServiceImp) CreateUser() error{
	fmt.Println("Creating a New User")
	u.userRepo.Create("testUser" , "user@example.com" , "hashedPassword")
	return nil 

}
