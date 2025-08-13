package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func GeneratePresignedPutURL(client *s3.PresignClient, bucket, key string, expiry time.Duration) (string, error) {
	params := &s3.PutObjectInput{
		Bucket:      aws.String(bucket),
		Key:         aws.String(key),
		ContentType: aws.String("application/pdf"),
		Metadata: map[string]string{
			"author":    "Puneet Vishnoi",
			"source":    "presigned-upload",
			"file-type": "pdf",
		},
	}
	req, err := client.PresignPutObject(context.TODO(), params, func(opt *s3.PresignOptions) {
		opt.Expires = expiry
	})
	if err != nil {
		return "", fmt.Errorf("presign PUT error: %w", err)
	}
	return req.URL, nil
}

func GeneratePresignedGetURL(client *s3.PresignClient, bucket, key string, expiry time.Duration) (string, error) {
	params := &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	}
	req, err := client.PresignGetObject(context.TODO(), params, func(opt *s3.PresignOptions) {
		opt.Expires = expiry
	})
	if err != nil {
		return "", fmt.Errorf("presign GET error: %w", err)
	}
	return req.URL, nil
}

func UploadUsingPresignedURL(url, filePath string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("open file: %w", err)
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		return fmt.Errorf("read file: %w", err)
	}

	req, err := http.NewRequest("PUT", url, bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("create PUT request: %w", err)
	}
	req.Header.Set("Content-Type", "application/pdf")
	req.Header.Set("x-amz-meta-author", "Puneet Vishnoi")
	req.Header.Set("x-amz-meta-source", "presigned-upload")
	req.Header.Set("x-amz-meta-file-type", "pdf")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("upload failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("upload failed with status: %s", resp.Status)
	}

	return nil
}

func main() {
	ctx := context.Background()

	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion("ap-south-1"),
		config.WithCredentialsProvider(
			aws.NewCredentialsCache(
				credentials.NewStaticCredentialsProvider("YOUR_ACCESS_KEY_ID", "YOUR_SECRET_ACCESS_KEY", ""),
			),
		))

	if err != nil {
		fmt.Printf("Unable to load AWS SDK config: %v\n", err)
		return
	}

	s3Client := s3.NewFromConfig(cfg)
	presignClient := s3.NewPresignClient(s3Client)

	bucket := "tests3buckethp"
	key := "sample.pdf"
	filePath := "2.pdf"
	expiry := 15 * time.Minute

	putURL, err := GeneratePresignedPutURL(presignClient, bucket, key, expiry)
	if err != nil {
		fmt.Printf("Failed to create upload URL: %v\n", err)
		return
	}
	fmt.Printf("📤 Upload PDF using this URL (PUT):\n%s\n\n", putURL)

	err = UploadUsingPresignedURL(putURL, filePath)
	if err != nil {
		fmt.Printf("Upload failed: %v\n", err)
		return
	}
	fmt.Println("✅ Upload successful.")

	getURL, err := GeneratePresignedGetURL(presignClient, bucket, key, expiry)
	if err != nil {
		fmt.Printf("Failed to create download URL: %v\n", err)
		return
	}
	fmt.Printf("📥 Download PDF using this URL (GET):\n%s\n", getURL)
}
