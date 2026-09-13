package services

import (
	"fmt"
	"mime/multipart"
	"path/filepath"
	"strings"

	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/interfaces"
)



type UploadService struct {
	uploadProvider interfaces.UploadService
}

func NewUploadService(uploadProvider interfaces.UploadService) *UploadService {
	return &UploadService{
		uploadProvider: uploadProvider,
	}
}




func (s *UploadService) UploadFile(file *multipart.FileHeader, productID string) (string, error) {
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !isValidImageExtension(ext) {
		return "", fmt.Errorf("invalid file extension")
	}
	path := fmt.Sprintf("products/%s/image%s", productID, ext)
	return s.uploadProvider.UploadFile(file, path)
}



func isValidImageExtension(ext  string) bool {
	switch ext {
	case ".jpg", ".jpeg", ".png", ".gif",".webp":
		return true
	default:
		return false
	}
}