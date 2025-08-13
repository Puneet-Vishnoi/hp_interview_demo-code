package main

import (
	"os"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
	"github.com/aws/aws-sdk-go/service/s3/s3manager"

	"fmt"
)

func DownloadFile(downloader *s3manager.Downloader, bucketName string, key string) error {
	file, err := os.Create(key)
	if err != nil {
		return err
	}

	defer file.Close()

	_, err = downloader.Download(
		file,
		&s3.GetObjectInput{
			Bucket: aws.String(bucketName),
			Key:    aws.String(key),
		},
	)

	return err
}

func main() {
	// // Load environment variables from .env file (optional, for local dev)
	// err := godotenv.Load()
	// if err != nil {
	// 	log.Println("No .env file found or failed to load, relying on existing env vars.")
	// }

	// // Create a new AWS session using environment variables
	// sess, err := session.NewSession(&aws.Config{})
	// if err != nil {
	// 	log.Fatalf("Failed to initialize AWS session: %v", err)
	// }

	//or

	// sess, err := session.NewSession(&aws.Config{
	// 	Region: aws.String("ap-south-1"),
	// 	Credentials: credentials.NewStaticCredentials(
	// 		"YOUR_ACCESS_KEY_ID",
	// 		"YOUR_SECRET_ACCESS_KEY",
	// 		"", // Optional session token (usually empty)
	// 	),
	// })

	// or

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
	downloader := s3manager.NewDownloader(sess)
	key := "Puneet_Vishnoi_Infogain.pdf"
	err = DownloadFile(downloader, bucketName, key)

	if err != nil {
		fmt.Printf("Couldn't download file: %v", err)
		return
	}

	fmt.Println("Successfully downloaded file")

}
