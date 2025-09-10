package util

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

func bind(ctx echo.Context, data interface{}) error {
	b := &echo.DefaultBinder{}

	if err := b.BindPathParams(ctx, data); err != nil {
		return err
	}

	method := ctx.Request().Method

	if method == http.MethodGet || method == http.MethodDelete || method == http.MethodHead {
		if err := b.BindQueryParams(ctx, data); err != nil {
			return err
		}
	}

	if err := b.BindBody(ctx, data); err != nil {
		return err
	}

	if err := b.BindHeaders(ctx, data); err != nil {
		return err
	}

	if err := ctx.Validate(data); err != nil {
		return err
	}

	return nil
}

type echoBinder struct{}

var _ echo.Binder = new(echoBinder)

func NewEchoBinder() *echoBinder {
	return &echoBinder{}
}

func (ecb *echoBinder) Bind(data interface{}, ctx echo.Context) error {
	return bind(ctx, data)
}
