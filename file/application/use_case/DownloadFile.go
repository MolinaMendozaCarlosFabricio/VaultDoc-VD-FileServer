package usecase

import (
	"strings"
	"voice-and-data/file-server.com/file/domain/repository"

	"github.com/gin-gonic/gin"
)

type DownloadFileUseCase struct {
	repo repository.FileRepository
}

func NewDownloadFileUseCase(repo repository.FileRepository)*DownloadFileUseCase{
	return&DownloadFileUseCase{repo: repo}
}

func(uc *DownloadFileUseCase)Execute(dir string, ctx *gin.Context)string{
	folders_file := strings.Split(dir, "/")
	if len(folders_file) > 3 || len(folders_file) < 3 {
		return "Error al obtener dirección del archivo"
	}
	dir_file := folders_file[0] + "/" + folders_file[1] + "/"
	filename := folders_file[2]
	uc.repo.DownloadFile(ctx, dir_file, filename)
	return ""
}