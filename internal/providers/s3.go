package providers

import (
	"context"
	"log"
	"mime/multipart"

	appConfig "github.com/AhmedElgmaizy19/GO-Ecommerce/internal/config"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type s3provider struct {
	client   *s3.Client
	uploader *transfermanager.Client
	buket    string
	endpoint string
}

func NewS3Provider(cfg *appConfig.Config) *s3provider {
	awsConfig, err := config.LoadDefaultConfig(context.TODO(),
		config.WithRegion(cfg.AWS.Region),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(cfg.AWS.AccessKeyID, cfg.AWS.SecretAccessKey, "")))
	if err != nil {
		log.Panicf("unable to load SDK config, %v", err)
	}
	client := s3.NewFromConfig(awsConfig, func(o *s3.Options) {
		if cfg.AWS.S3Endpoint != "" {
			o.BaseEndpoint = aws.String(cfg.AWS.S3Endpoint)
			o.UsePathStyle = true
		}
	})
	uploader := transfermanager.New(client)
	return &s3provider{
		client:   client,
		uploader: uploader,
		buket:    cfg.AWS.S3Bucket,
		endpoint: cfg.AWS.S3Endpoint,
	}
}

func (s *s3provider) UploadFile(file *multipart.FileHeader, Path string) (string, error) {
	src, err := file.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	output, err := s.uploader.UploadObject(context.TODO(), &transfermanager.UploadObjectInput{
		Bucket: aws.String(s.buket),
		Key:    aws.String(Path),
		Body:   src,
	})
	if err != nil {
		return "", err
	}
	log.Printf("File uploaded to S3: %s\n", aws.ToString(output.Location))
	return aws.ToString(output.Key), nil
}

func (s *s3provider) DeleteFile(Path string) error {
	_, err := s.client.DeleteObject(context.TODO(), &s3.DeleteObjectInput{
		Bucket: aws.String(s.buket),
		Key:    aws.String(Path),
	})
	if err != nil {
		return err
	}
	return nil
}
