package middleware

import "github.com/gin-gonic/gin"

func BsicAuth() gin.HandlerFunc{
	return gin.BasicAuth(gin.Accounts{
		"account/user_name" : "password",
	})
}