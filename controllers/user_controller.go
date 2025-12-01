package controllers

import "github.com/labstack/echo/v4"

func Me(c echo.Context) error {
	user := c.Get("user")
	return c.JSON(200, user)
}
