package main

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// Uploads a file to S3 directly (no presigned URL)
func UploadFileToS3(ctx context.Context, client *s3.Client, bucketName, key, filePath string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("open file: %w", err)
	}
	defer file.Close()

	input := &s3.PutObjectInput{
		Bucket:      aws.String(bucketName),
		Key:         aws.String(key),
		Body:        file,
		ContentType: aws.String("application/pdf"),
		Metadata: map[string]string{
			"author":    "Puneet Vishnoi",
			"source":    "local-upload",
			"file-type": "pdf",
		},
	}

	output, err := client.PutObject(ctx, input)
	if err != nil {
		return fmt.Errorf("put object: %w", err)
	}

	fmt.Println("ETag:", aws.ToString(output.ETag))
	return nil
}

// Downloads a file from S3 directly (no presigned URL)
func DownloadFileFromS3(ctx context.Context, client *s3.Client, bucketName, key, destPath string) error {
	input := &s3.GetObjectInput{
		Bucket: aws.String(bucketName),
		Key:    aws.String(key),
	}

	result, err := client.GetObject(ctx, input)
	if err != nil {
		return fmt.Errorf("get object: %w", err)
	}
	defer result.Body.Close()

	outFile, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("create file: %w", err)
	}
	defer outFile.Close()

	_, err = io.Copy(outFile, result.Body)
	if err != nil {
		return fmt.Errorf("write file: %w", err)
	}

	return nil
}

func main() {
	ctx := context.Background()

	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion("ap-south-1"),
		config.WithCredentialsProvider(
			aws.NewCredentialsCache(
				credentials.NewStaticCredentialsProvider("YOUR_ACCESS_KEY_ID", "YOUR_SECRET_ACCESS_KEY", ""),
			),
		),
	)
	if err != nil {
		fmt.Printf("AWS config error: %v\n", err)
		return
	}

	s3Client := s3.NewFromConfig(cfg)

	bucket := "tests3buckethp"
	key := "sample.pdf"
	localUploadFilePath := "2.pdf"
	localDownloadFilePath := "downloaded_sample.pdf"

	// Upload
	if err := UploadFileToS3(ctx, s3Client, bucket, key, localUploadFilePath); err != nil {
		fmt.Printf("❌ Upload failed: %v\n", err)
		return
	}
	fmt.Println("✅ Upload successful.")

	// Download
	if err := DownloadFileFromS3(ctx, s3Client, bucket, key, localDownloadFilePath); err != nil {
		fmt.Printf("❌ Download failed: %v\n", err)
		return
	}
	fmt.Println("✅ Download successful.")
}
