package controllers

import (
	usecase "voice-and-data/file-server.com/file/application/use_case"
	"voice-and-data/file-server.com/file/infrastructure"

	"github.com/gin-gonic/gin"
)

type DownloadFileController struct {
	uc usecase.DownloadFileUseCase
}

func NewDownloadFileController()*DownloadFileController{
	fileManager := infrastructure.GetFileManager()
	uc := usecase.NewDownloadFileUseCase(fileManager)
	return&DownloadFileController{uc: *uc}
}

func(c *DownloadFileController)Execute(ctx *gin.Context){
	dir_file := ctx.Param("dir")

	if len(dir_file) > 0 && dir_file[0] == '/' {
        dir_file = dir_file[1:]
    }

	c.uc.Execute(dir_file, ctx)
}