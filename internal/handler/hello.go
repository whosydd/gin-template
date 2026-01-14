package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// HelloHandler handles hello-related requests
type HelloHandler struct{}

// NewHelloHandler creates a new HelloHandler
func NewHelloHandler() *HelloHandler {
	return &HelloHandler{}
}

// Hello returns a hello world message
// @Summary      Hello World
// @Description  Returns a hello world greeting message
// @Tags         hello
// @Produce      json
// @Success      200  {object}  map[string]string
// @Router       /hello [get]
func (h *HelloHandler) Hello(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "hello world",
	})
}

// HelloName returns a personalized greeting
// @Summary      Hello with name
// @Description  Returns a personalized greeting message
// @Tags         hello
// @Produce      json
// @Param        name  path      string  true  "Name to greet"
// @Success      200   {object}  map[string]string
// @Router       /hello/{name} [get]
func (h *HelloHandler) HelloName(c *gin.Context) {
	name := c.Param("name")
	c.JSON(http.StatusOK, gin.H{
		"message": "hello " + name,
	})
}
