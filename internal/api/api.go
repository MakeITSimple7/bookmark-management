package api

import (
	"github.com/MakeITSimple7/bookmark-management/internal/handler"
	"github.com/MakeITSimple7/bookmark-management/internal/service"
	"github.com/gin-gonic/gin"
)

type Engine interface {
	Start() error
}

type engine struct {
	app *gin.Engine
}

func NewEngine() Engine {
	app := &engine {
		app: gin.Default(),
	}
	app.initRoutes()
	return app
}

func (e *engine) Start() error {
	return e.app.Run(":8080")
}

func (e *engine) initRoutes() {
	// genpass handler
	genPassSvc := service.NewGenPass()
	genPassHandler := handler.NewGenPass(genPassSvc)
	e.app.GET("/generate-password", genPassHandler.GeneratePassword)

}