package adapters

import (
	"fmt"
	"mime/multipart"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

type FileManager struct{}

func NewFileManager()*FileManager{
	return&FileManager{}
}

func(f *FileManager)UploadFile(file *multipart.FileHeader, foldersDir string, name string, ctx *gin.Context)(string, error){
	var err error
	newDir := os.Getenv("FILES_DIR") + foldersDir	

	// Ruta final
	dst := filepath.Join(newDir, name)

	if err := ctx.SaveUploadedFile(file, dst); err != nil {
		fmt.Println("Error al almacenar archivo", err)
		return dst, err
	}
	fmt.Println("Archivo almacenado en la ubicación:", dst)

	return dst, err
}

func(f *FileManager)DownloadFile(ctx *gin.Context, dir, filename string){
	fmt.Println(os.Getenv("FILES_DIR") + dir + filename)
	ctx.FileAttachment(os.Getenv("FILES_DIR") + dir + filename, filename)
}

func(f *FileManager)DeleteFile(dir_file string)error{
	err := os.Remove(os.Getenv("FILES_DIR") + dir_file)
	return err
}

func(f *FileManager)CreateDir(dir_folder, folder_name string)error{
	fmt.Println(os.Getenv("FILES_DIR") + dir_folder + "/" + folder_name)
	path := filepath.Join(os.Getenv("FILES_DIR"), dir_folder, folder_name)
	if _, err := os.Stat(path); os.IsNotExist(err) {
    	if err := os.MkdirAll(path, 0755); err != nil {
        	fmt.Println("Error al crear carpeta:", err)
        	return err
    	}
	}
	return nil
}