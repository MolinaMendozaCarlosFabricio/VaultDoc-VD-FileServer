package routes

import (
	"voice-and-data/file-server.com/file/infrastructure/controllers"

	"github.com/gin-gonic/gin"
)

func FilesRoutes(r *gin.Engine){
	g := r.Group("files")
	{
		g.POST("/", controllers.NewUploadFileController().Execute)
		g.GET("/*dir", controllers.NewDownloadFileController().Execute)
		g.DELETE("/*dirFile", controllers.NewDeleteFileController().Execute)
		g.POST("/folder/", controllers.NewCreateDirControlloer().Execute)
	}
}