package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
)

func GeneratePresignedPutURL(svc *s3.S3, bucketName, key string, expiry time.Duration) (string, error) {
	req, _ := svc.PutObjectRequest(&s3.PutObjectInput{
		Bucket:      aws.String(bucketName),
		Key:         aws.String(key),
		ContentType: aws.String("application/pdf"),
	})
	return req.Presign(expiry)
}

func GeneratePresignedGetURL(svc *s3.S3, bucketName, key string, expiry time.Duration) (string, error) {
	req, _ := svc.GetObjectRequest(&s3.GetObjectInput{
		Bucket: aws.String(bucketName),
		Key:    aws.String(key),
	})
	return req.Presign(expiry)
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

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("upload failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("upload failed with status: %s", resp.Status)
	}

	return nil
}

func main() {
	sess, err := session.NewSessionWithOptions(session.Options{
		Profile: "default", // AWS profile
		Config: aws.Config{
			Region: aws.String("ap-south-1"),
		},
	})
	if err != nil {
		fmt.Printf("AWS session error: %v\n", err)
		return
	}

	s3Client := s3.New(sess)
	bucket := "tests3buckethp"
	key := "sample.pdf"
	filePath := "2.pdf"
	expiry := 15 * time.Minute

	// 1. Generate PUT pre-signed URL
	putURL, err := GeneratePresignedPutURL(s3Client, bucket, key, expiry)
	if err != nil {
		fmt.Printf("Failed to create upload URL: %v\n", err)
		return
	}
	fmt.Printf("📤 Upload PDF using this URL (PUT):\n%s\n\n", putURL)

	// 2. Upload the file using PUT URL
	err = UploadUsingPresignedURL(putURL, filePath)
	if err != nil {
		fmt.Printf("Upload failed: %v\n", err)
		return
	}
	fmt.Println("✅ Upload successful.")

	// 3. Generate GET pre-signed URL
	getURL, err := GeneratePresignedGetURL(s3Client, bucket, key, expiry)
	if err != nil {
		fmt.Printf("Failed to create download URL: %v\n", err)
		return
	}
	fmt.Printf("📥 Download PDF using this URL (GET):\n%s\n", getURL)
}
