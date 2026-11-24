package user

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	UserService *UserService
}

func GetUserHandler(uS *UserService) *UserHandler {
	return &UserHandler{UserService: uS}
}

func (uH *UserHandler) RegisterH(c *gin.Context) {
	var registerUserInput RegisterUserInput

	if err := c.ShouldBindJSON(&registerUserInput); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid json",
		})
		return
	}

	res, err := uH.UserService.RegisterUser(c, registerUserInput)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, res)

}

func (uH *UserHandler) LoginH(c *gin.Context) {
	var loginI LoginInput
	if err := c.ShouldBindJSON(&loginI); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "invalid json",
		})
		return
	}
	out, err := uH.UserService.Login(c, loginI)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, out)
}
