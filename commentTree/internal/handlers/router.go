package handlers

import "github.com/wb-go/wbf/ginext"

func NewRouter(h * commentHandler) *ginext.Engine {
	router := ginext.New("release")
	router.Use(ginext.Logger())
	router.Use(ginext.Recovery())
	router.POST("/comments", h.CreateComment)
	router.GET("/comments", h.GetComments)
	router.DELETE("/comments/:id", h.DeleteComment)
	router.GET("/comments/search", h.SearchComments)
	router.StaticFile("/", "/app/internal/static/index.html")
	router.StaticFile("/app.js", "/app/internal/static/app.js")
	router.StaticFile("/styles.css", "/app/internal/static/styles.css")

	return router
}
