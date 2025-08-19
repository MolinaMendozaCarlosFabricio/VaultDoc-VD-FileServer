package infrastructure

import "voice-and-data/file-server.com/file/infrastructure/adapters"

var fileManager adapters.FileManager

func InitFileManager(){
	fileManager = *adapters.NewFileManager()
}

func GetFileManager()*adapters.FileManager{
	return &fileManager
}