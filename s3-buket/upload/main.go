package main

import (
	"mime"
	"os"
	"path/filepath"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3/s3manager"

	"fmt"
)

func UploadFile(uploader *s3manager.Uploader, filePath string, bucketName string, fileName string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}

	defer file.Close()

	// Get file extension and MIME type
	ext := filepath.Ext(fileName) // e.g. ".pdf"
	mimeType := mime.TypeByExtension(ext)// "application/pdf", "text/plain", image/png
	if mimeType == "" {
		mimeType = "application/octet-stream" // Fallback for unknown types
	}

	_, err = uploader.Upload(&s3manager.UploadInput{
		Bucket:             aws.String(bucketName),
		Key:                aws.String(fileName),
		Body:               file,
		ContentDisposition: aws.String(fmt.Sprintf(`attachment; filename="%s"`, fileName)),
		ContentType:        aws.String(mimeType),
		Metadata: map[string]*string{
			"Uploaded-By": aws.String("YourApp"),
		},
	})

	return err
}

func main() {
	sess, err := session.NewSessionWithOptions(session.Options{
		Profile: "default",
		Config: aws.Config{
			Region: aws.String("ap-south-1"),
		},
	})

	if err != nil {
		fmt.Printf("Failed to initialize new session: %v", err)
		return
	}

	bucketName := "tests3buckethp"
	uploader := s3manager.NewUploader(sess)
	filename := "1.pdf"

	err = UploadFile(uploader, "1.pdf", bucketName, filename)
	if err != nil {
		fmt.Printf("Failed to upload file: %v", err)
	}

	fmt.Println("Successfully uploaded file!")
}
