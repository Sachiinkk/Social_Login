package routes

import (
	"go-echo-google-social-login/controllers"
	"go-echo-google-social-login/middleware"
	"go-echo-google-social-login/utils"

	"github.com/labstack/echo/v4"
)

func RegisterRouter(e *echo.Echo) {
	utils.Init0Auth()
	e.GET("/", func(c echo.Context) error {
		return c.String(200, "Google Auth Working")
	})

	e.GET("/auth/google/login", controllers.GoogleLogin)
	e.GET("/auth/google/callback", controllers.GoogleCallBack)

	// Protected
	p := e.Group("/", middleware.JWTMiddleware)
	p.GET("me", controllers.Me)
}
