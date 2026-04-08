package app

import (
	"github.com/gin-gonic/gin"
)

func Run() {
	r := gin.Default()
	// rest.SetupRoutes(r)
	r.Run()
}
