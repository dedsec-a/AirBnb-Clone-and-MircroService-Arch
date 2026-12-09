package service

import (
	db "AuthinGo/db/reposetries"
	"AuthinGo/models"
	"AuthinGo/utils"
	"fmt"
)

type UserService interface {
	GetUserByID() error 
	CreateUser() (*models.User, error)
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

func (u *UserServiceImp) CreateUser() (*models.User, error) {
	fmt.Println("Creating a New User")
	password := "test@password"
	hassed_password , err  := utils.HashPassoword(password)

	if err!= nil{
		fmt.Println("Error Hashing the password")
		return nil, err
	}
	// Pass the hashed password to the repository and propagate database errors.
	user, err := u.userRepo.Create("testUser3", "user@example2.com", hassed_password)
	if err != nil {
		return nil, fmt.Errorf("create user in repository: %w", err)
	}

	if user == nil {
		return nil, fmt.Errorf("create user in repository returned no user")
	}

	return user, nil
}
