package controllers

import (
	"fmt"
	"net/http"
	usecase "voice-and-data/file-server.com/file/application/use_case"
	"voice-and-data/file-server.com/file/infrastructure"

	"github.com/gin-gonic/gin"
)

type UploadFileController struct {
	uc usecase.UploadFileUseCase
}

func NewUploadFileController()*UploadFileController{
	fileManager := infrastructure.GetFileManager()
	uc := usecase.NewUploadFileUseCase(fileManager)
	return&UploadFileController{uc: *uc}
}

func(c *UploadFileController)Execute(ctx *gin.Context){
	file, err := ctx.FormFile("file")
	name := ctx.PostForm("filename")
	folder := ctx.PostForm("folder")

	if err != nil {
		errorMessage := "Error al obtener archivo de la solicitud http:"
		fmt.Println(errorMessage, err)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"Message": errorMessage,
			"Error": err,
		})
	}
	
	dir, err := c.uc.Execute(file, folder, name, ctx)
	if err != nil {
		errorMessage := "Error al almacenar archivo en el servidor:"
		fmt.Println(errorMessage, err)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"Message": errorMessage,
			"Error": err,
		})
	}

	ctx.JSON(http.StatusOK, gin.H{
		"Message": "Archivo guardado",
		"Filename": name,
		"Dir": dir,
	})
}