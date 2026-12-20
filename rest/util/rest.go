package util

import (
	"github.com/labstack/echo/v5"
	"github.com/mateothegreat/multilog"
)

type ResponseError struct {
	Message string `json:"message"`
}

func HandleException(c *echo.Context, code int, message string, err error) error {
	fields := map[string]interface{}{
		"code":    code,
		"message": message,
	}
	if err != nil {
		fields["error"] = err.Error()
	}
	multilog.Error("util", "error handling request", fields)
	return c.JSON(code, ResponseError{Message: message})
}
