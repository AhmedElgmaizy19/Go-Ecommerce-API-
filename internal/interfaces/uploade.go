package interfaces

import "mime/multipart"

type UploadService interface {
	UploadFile(file *multipart.FileHeader,Path string) (string, error)
	DeleteFile(Path string) error
}	