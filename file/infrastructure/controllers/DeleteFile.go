package controllers

import (
	"fmt"
	"net/http"
	usecase "voice-and-data/file-server.com/file/application/use_case"
	"voice-and-data/file-server.com/file/infrastructure"

	"github.com/gin-gonic/gin"
)

type DeleteFileController struct {
	uc usecase.DeleteFileUseCase
}

func NewDeleteFileController()*DeleteFileController{
	fileManager := infrastructure.GetFileManager()
	uc := usecase.NewDeleteFileUseCase(fileManager)
	return&DeleteFileController{uc: *uc}
}

func(c *DeleteFileController)Execute(ctx *gin.Context){
	dir_file := ctx.Param("dirFile")

	if err := c.uc.Execute(dir_file); err != nil {
		errorMessage := "No fue posible eliminar el archivo"
		fmt.Println(errorMessage, err)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"Message": errorMessage,
			"Error": err,
		})
	}

	ctx.JSON(http.StatusOK, gin.H{
		"Message": "Archivo eliminado",
	})
}