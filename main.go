package main

import (
	"product-search/config"
	"product-search/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	es := config.InitElasticsearch()

	r := gin.Default()
	r.GET("/search", handlers.SearchProducts(es))

	r.Run(":8080")
}
