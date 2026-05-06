package handler

import (
	"net/http"

	"github.com/MakeITSimple7/bookmark-management/internal/service"
	"github.com/gin-gonic/gin"
)

const passwordLength = 12

type GenPass interface {
	GeneratePassword(c *gin.Context)
}

type genPassHandler struct {
	genPassService service.GenPass
}

func NewGenPass(genPassService service.GenPass) GenPass {
	return &genPassHandler{
		genPassService: genPassService,
	}
}

func (s *genPassHandler) GeneratePassword(c *gin.Context) {
	pass, err := s.genPassService.GeneratePassword(passwordLength) // You can adjust the length as needed
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Internal Server Err"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"password": pass})
}