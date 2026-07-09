package http

import(
	"net/http"

	"github.com/eubrunocase/cronos/api-core/internal/infra/http/handler"
	"github.com/gin-gonic/gin"
)

func NewRouter(txHandler *handler.TransactionHandler) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": 		"ok",
			"service":		"api-core",
		})
	})

	v1 := r.Group("/v1")
	{
		v1.POST("/transactions", txHandler.Create)
		v1.GET("/transactions/:id", txHandler.GetById)
	}
	return r
}