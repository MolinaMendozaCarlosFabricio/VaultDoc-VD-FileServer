package usecase

import (
	"mime/multipart"
	"voice-and-data/file-server.com/file/domain/repository"

	"github.com/gin-gonic/gin"
)

type UploadFileUseCase struct {
	repo repository.FileRepository
}

func NewUploadFileUseCase(repo repository.FileRepository)*UploadFileUseCase{
	return&UploadFileUseCase{repo: repo}
}

func(uc *UploadFileUseCase)Execute(
	file *multipart.FileHeader,
	folder string,
	name string,
	ctx *gin.Context,
)(string, error){
	return uc.repo.UploadFile(file, folder, name, ctx)
}