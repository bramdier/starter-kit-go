package services

import (
	"starter-kit-go/models"
	"starter-kit-go/repositories"
	"starter-kit-go/utils"
)

func Login(email, password string) (*models.User, error) {
	user, err := repositories.FindUserByEmail(email)
	if err != nil {
		return nil, err
	}

	if !utils.CheckPasswordHash(password, user.Password) {
		return nil, nil
	}

	return user, nil
}
