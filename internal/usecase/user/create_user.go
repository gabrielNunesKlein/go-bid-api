package user

import (
	"context"
	"gobid/internal/validator"
)

type CreateUserReq struct {
	UserName     string `json:"user_name"`
	Email        string `json:"email"`
	Password 	 string `json:"passwordh"`
	Bio          string `json:"bio"`
}

func (req CreateUserReq) Valid(ctx context.Context) validator.Evaluator {
	var eval validator.Evaluator

	eval.CheckField(validator.NotBlank(req.UserName), "user_name", "this field must cannot be empty")

	eval.CheckField(validator.NotBlank(req.Email), "email", "this field must cannot be empty")
	eval.CheckField(validator.Matches(req.Email, validator.EmailRX), "email", "must be a valid email")

	eval.CheckField(validator.NotBlank(req.Bio), "bio", "this field must cannot be empty")
	eval.CheckField(
		validator.MinChars(req.Bio, 10) &&
		validator.MaxChars(req.Bio, 255), "bio", "this field must have a length between 10 and 255")
		
	eval.CheckField(validator.MaxChars(req.Password, 8), "password", "password must be bigger than 8 chars")

	return eval
}