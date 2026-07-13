package utils

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	awscreds "github.com/aws/aws-sdk-go-v2/credentials"
	s3 "github.com/aws/aws-sdk-go-v2/service/s3"
)

var S3Client *s3.Client

// InitS3 initializes the Amazon S3 Client using credentials from environment variables
func InitS3() {
	accessKey := os.Getenv("AWS_ACCESS_KEY_ID")
	secretKey := os.Getenv("AWS_SECRET_ACCESS_KEY")
	region := os.Getenv("AWS_REGION")

	if accessKey == "" || secretKey == "" || region == "" {
		fmt.Println("Warning: AWS S3 credentials are not fully configured. Image uploads will be disabled.")
		return
	}

	// Build custom credential provider
	creds := awscreds.NewStaticCredentialsProvider(accessKey, secretKey, "")

	cfg, err := awsconfig.LoadDefaultConfig(context.TODO(),
		awsconfig.WithRegion(region),
		awsconfig.WithCredentialsProvider(creds),
	)
	if err != nil {
		fmt.Println("Failed to load AWS configuration:", err)
		return
	}

	S3Client = s3.NewFromConfig(cfg)
	fmt.Println("Successfully initialized AWS S3 Client!")
}

// UploadToS3 uploads a file buffer to the configured S3 bucket and returns its public URL
func UploadToS3(filename string, file io.Reader, contentType string) (string, error) {
	if S3Client == nil {
		return "", fmt.Errorf("S3 client is not initialized")
	}

	bucketName := os.Getenv("AWS_S3_BUCKET")
	if bucketName == "" {
		return "", fmt.Errorf("AWS_S3_BUCKET is not set in environment variables")
	}

	region := os.Getenv("AWS_REGION")

	_, err := S3Client.PutObject(context.TODO(), &s3.PutObjectInput{
		Bucket:      aws.String(bucketName),
		Key:         aws.String(filename),
		Body:        file,
		ContentType: aws.String(contentType),
	})
	if err != nil {
		return "", fmt.Errorf("failed to upload object to S3: %w", err)
	}

	// Generate public S3 URL
	fileURL := fmt.Sprintf("https://%s.s3.%s.amazonaws.com/%s", bucketName, region, filename)
	return fileURL, nil
}

// DeleteFromS3 deletes an object from S3 given its key (filename)
func DeleteFromS3(filename string) error {
	if S3Client == nil {
		return fmt.Errorf("S3 client is not initialized")
	}

	bucketName := os.Getenv("AWS_S3_BUCKET")
	if bucketName == "" {
		return fmt.Errorf("AWS_S3_BUCKET is not set in environment variables")
	}

	_, err := S3Client.DeleteObject(context.TODO(), &s3.DeleteObjectInput{
		Bucket: aws.String(bucketName),
		Key:    aws.String(filename),
	})
	if err != nil {
		return fmt.Errorf("failed to delete object from S3: %w", err)
	}

	return nil
}
