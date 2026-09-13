package providers

import (
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
)


type LocalProvider struct {
	basePath string
}

func NewLocalProvider(basePath string) *LocalProvider {
	return &LocalProvider{
		basePath: basePath,
	}
}



func (p *LocalProvider) UploadFile(file *multipart.FileHeader, Path string) (string, error) {
	fullPath := filepath.Join(p.basePath, Path)
	if err := os.MkdirAll(filepath.Dir(fullPath), os.ModePerm); err != nil {
		return "", err
	}

	src,err :=file.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	dst, err := os.Create(fullPath)
	if err != nil {
		return "", err
	}
	defer dst.Close()
	
	if _, err := io.Copy(dst, src); err != nil {
		return "", err
	}
	return fullPath, nil
}

func (p *LocalProvider) DeleteFile(Path string) error {
	fullPath := filepath.Join(p.basePath, Path)
	return os.Remove(fullPath)
}