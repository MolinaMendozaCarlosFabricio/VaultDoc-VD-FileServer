package usecase

import "voice-and-data/file-server.com/file/domain/repository"

type DeleteFileUseCase struct {
	repo repository.FileRepository
}

func NewDeleteFileUseCase(repo repository.FileRepository)*DeleteFileUseCase{
	return&DeleteFileUseCase{repo: repo}
}

func(uc *DeleteFileUseCase)Execute(dir string)error{
	return uc.repo.DeleteFile(dir)
}