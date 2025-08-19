package repository

import (
	"mime/multipart"

	"github.com/gin-gonic/gin"
)

type FileRepository interface {
	UploadFile(file *multipart.FileHeader, foldersDir string, name string, ctx *gin.Context)(string, error)
	DownloadFile(ctx *gin.Context, dir, filename string)
	DeleteFile(dir_file string)error
	CreateDir(dir_folder, folder_name string)error
}