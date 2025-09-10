package util

import "github.com/go-playground/validator/v10"

var validate *validator.Validate

func Init() {
	validate = validator.New()
}

func Validate(s interface{}) error {
	return validate.Struct(s)
}

func RegisterValidation(tag string, fn validator.Func, callValidationEvenIfNull ...bool) error {
	return validate.RegisterValidation(tag, fn, callValidationEvenIfNull...)
}

type customValidator struct {
	validate *validator.Validate
}

func NewValidator() *customValidator {
	Init()
	return &customValidator{
		validate: validate,
	}
}

func (c *customValidator) Validate(data interface{}) error {
	return c.validate.Struct(data)
}
