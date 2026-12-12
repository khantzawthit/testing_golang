package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func HelloWorldHandler(c *gin.Context) {
	resp := make(map[string]string)
	resp["message"] = "Hello World"

	c.JSON(http.StatusOK, resp)
}

func HealthzHanlder(c *gin.Context) {
	resp := make(map[string]string)
	resp["status"] = "ok"
	resp["service"] = "golang rest api"
	c.JSON(http.StatusOK, resp)
}

func ReadyHanlder(c *gin.Context) {
	resp := make(map[string]string)
	resp["ready"] = "true"
	c.JSON(http.StatusOK, resp)
}
