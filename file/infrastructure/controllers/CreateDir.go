package controllers

import (
	"fmt"
	"net/http"
	"os"
	usecase "voice-and-data/file-server.com/file/application/use_case"
	"voice-and-data/file-server.com/file/infrastructure"

	"github.com/gin-gonic/gin"
)

type CreateDirController struct {
	uc *usecase.CreateDirUseCase
}

func NewCreateDirControlloer()*CreateDirController{
	fileManager := infrastructure.GetFileManager()
	uc := usecase.NewCreateDirUseCase(fileManager)
	return&CreateDirController{uc: uc}
}

func(c *CreateDirController)Execute(ctx *gin.Context){
	var input struct{
		Folder_name string `json:"folder"`
		Folder_dir	string `json:"dir"`
	}
	fmt.Println("Departamento:", input.Folder_dir, "| Folder:", input.Folder_name)
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"Message": "Entrada de datos no válida",
			"Error": err,
		})
		return
	}

	if err := c.uc.Execute(input.Folder_dir, input.Folder_name); err != nil {
		messageError := "Error al crear carpeta"
		fmt.Println(messageError, err)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"Message": messageError,
			"Error": err,
		})
	}

	ctx.JSON(http.StatusOK, gin.H{
		"Message": "Carpeta creada",
		"Dir": os.Getenv("FILES_DIR") + input.Folder_dir + "/" + input.Folder_name,
	})
}