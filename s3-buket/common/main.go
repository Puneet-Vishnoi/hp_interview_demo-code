package main

import (
	"fmt"
	"io"
	"os"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
)

// Uploads a file to S3 directly (no presigned URL)
func UploadFileToS3(svc *s3.S3, bucketName, key, filePath string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("open file: %w", err)
	}
	defer file.Close()

	output, err := svc.PutObject(&s3.PutObjectInput{
		Bucket:      aws.String(bucketName),
		Key:         aws.String(key),
		Body:        file,
		ContentType: aws.String("application/pdf"),
	})
	if err != nil {
		return fmt.Errorf("put object: %w", err)
	}

	// Optional: output contains metadata like ETag, VersionId, etc.
	fmt.Println("ETag:", aws.StringValue(output.ETag))
	return nil
}

// Downloads a file from S3 directly (no presigned URL)
func DownloadFileFromS3(svc *s3.S3, bucketName, key, destPath string) error {
	result, err := svc.GetObject(&s3.GetObjectInput{
		Bucket: aws.String(bucketName),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("get object: %w", err)
	}
	defer result.Body.Close()

	outFile, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("create file: %w", err)
	}
	defer outFile.Close()

	_, err = io.Copy(outFile, result.Body) // _ is integer represent total no of bytes copied 
	if err != nil {
		return fmt.Errorf("write file: %w", err)
	}

	return nil
}

func main() {
	// sess, err := session.NewSessionWithOptions(session.Options{
	// 	Profile: "default", // AWS credentials profile
	// 	Config: aws.Config{
	// 		Region: aws.String("ap-south-1"),
	// 	},
	// })

	sess, err := session.NewSession(&aws.Config{
		Region: aws.String("ap-south-1"),
		Credentials: credentials.NewStaticCredentials(
			"YOUR_ACCESS_KEY_ID",
			"YOUR_SECRET_ACCESS_KEY",
			"", // Optional session token (usually empty)
		),
	})

	if err != nil {
		fmt.Printf("AWS session error: %v\n", err)
		return
	}

	s3Client := s3.New(sess)
	bucket := "tests3buckethp"
	key := "sample.pdf"
	localUploadFilePath := "2.pdf"
	localDownloadFilePath := "downloaded_sample.pdf"

	// Upload
	err = UploadFileToS3(s3Client, bucket, key, localUploadFilePath)
	if err != nil {
		fmt.Printf("❌ Upload failed: %v\n", err)
		return
	}
	fmt.Println("✅ Upload successful.")

	// Download
	err = DownloadFileFromS3(s3Client, bucket, key, localDownloadFilePath)
	if err != nil {
		fmt.Printf("❌ Download failed: %v\n", err)
		return
	}
	fmt.Println("✅ Download successful.")
}
