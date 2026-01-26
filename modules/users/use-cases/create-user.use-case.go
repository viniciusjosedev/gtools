package usecases

import (
	"context"
	"fmt"
	"gtools/ent"
	"gtools/services/bcrypt"
)

type CreateUserUseCaseDto struct {
	Name string
	Email string
	Password string
	Db *ent.Client
	Cx context.Context
}


func CreateUserUseCase(data CreateUserUseCaseDto) {
	passwordHash, err := bcrypt.HashPassword(data.Password)

	err = data.Db.User.Create().SetName(data.Name).SetEmail(data.Email).SetPassword(passwordHash).Exec(data.Cx)

	if err != nil {
		fmt.Println("test")
	}
}