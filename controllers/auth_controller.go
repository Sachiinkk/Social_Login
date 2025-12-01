package controllers

import (
	"context"
	"go-echo-google-social-login/repository"
	"go-echo-google-social-login/utils"
	"net/http"

	"github.com/labstack/echo/v4"
)

func GoogleLogin(c echo.Context) error {
	state, _ := utils.RandState()

	cookie := new(http.Cookie)
	cookie.Name = "oauthstate"
	cookie.Value = state
	c.SetCookie(cookie)
	url := utils.OauthConfig.AuthCodeURL(state)
	return c.Redirect(http.StatusTemporaryRedirect, url)

}

func GoogleCallBack(c echo.Context) error {
	ctx := context.Background()

	//validate state
	state := c.QueryParam("state")
	cookie, _ := c.Cookie("oauthstate")
	if cookie.Value != state {
		return c.String(400, "invalid state")
	}
	//Exchange token

	code := c.QueryParam("code")
	token, err := utils.OauthConfig.Exchange(ctx, code)
	if err != nil {
		return c.String(500, "token exchange failed")
	}

	rawId, _ := token.Extra("id_token").(string)
	idToken, err := utils.OIDCVerifier.Verify(ctx, rawId)

	if err != nil {
		return c.String(401, "invalid id token")
	}

	var claims struct {
		Sub     string `json:"sub"`
		Email   string `json:"email"`
		Name    string `json:"name"`
		Picture string `json:"picture"`
	}

	idToken.Claims(&claims)
	userID, err := repository.UpsertUser("google", claims.Sub, claims.Email, claims.Name, claims.Picture)

	if err != nil {
		return c.String(500, err.Error())
	}
	jwtToken, _ := utils.GenerateJWT(userID, claims.Email)

	http.SetCookie(c.Response(), &http.Cookie{
		Name:  "session",
		Value: jwtToken,
		Path:  "/",
	})

	return c.JSON(200, map[string]interface{}{
		"message": "login success",
		"token":   jwtToken,
	})
}
