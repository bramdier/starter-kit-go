package repositories

import (
	"context"
	"starter-kit-go/config"
	"starter-kit-go/models"
)

func FindUserByEmail(email string) (*models.User, error) {
	row := config.DB.QueryRow(context.Background(), "SELECT id, username, email, password FROM users WHERE email=$1", email)

	user := &models.User{}
	err := row.Scan(&user.ID, &user.Username, &user.Email, &user.Password)
	if err != nil {
		return nil, err
	}
	return user, nil
}
