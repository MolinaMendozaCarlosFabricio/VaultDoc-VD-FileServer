package usecase

import (
	"fmt"
	"voice-and-data/file-server.com/file/domain/repository"
)

type CreateDirUseCase struct {
	repo repository.FileRepository
}

func NewCreateDirUseCase(repo repository.FileRepository)*CreateDirUseCase{
	return&CreateDirUseCase{repo: repo}
}

func(uc *CreateDirUseCase)Execute(dir_folder, folder_name string)error{
	fmt.Println("Departamento:", dir_folder, "| Folder:", folder_name)
	return uc.repo.CreateDir(dir_folder, folder_name)
}