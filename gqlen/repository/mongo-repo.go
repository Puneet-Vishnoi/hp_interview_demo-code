package repository

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/Puneet-Vishnoi/graphql-server/graph/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type VideoRepository interface {
	Save(video *model.Video) error
	FindAll() ([]*model.Video, error)
}

type database struct {
	client *mongo.Client
}

const (
	DATABASE   = "grpahql"
	COLLECTION = "videos"
)

func New() VideoRepository {

	// mongodb+serv://USERNAME:PASSWORD@HOST:PORT
	// MONGODB := os.Getenv("MONGODB")
	clientOptions := options.Client().ApplyURI("mongodb://localhost:27017/")

	clientOptions = clientOptions.SetMaxPoolSize(50)

	ctx, _ := context.WithTimeout(context.Background(), 30*time.Second)

	dbClient, err := mongo.Connect(ctx, clientOptions)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("connected to db")

	return &database{
		client: dbClient,
	}
}

func (db *database) Save(video *model.Video) error {
	collection := db.client.Database(DATABASE).Collection(COLLECTION)
	_, err := collection.InsertOne(context.TODO(), video)
	
	return err
}

func (db *database) FindAll() ([]*model.Video, error) {
	collection := db.client.Database(DATABASE).Collection(COLLECTION)
	cursor, err := collection.Find(context.TODO(), bson.D{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())

	var result []*model.Video
	for cursor.Next(context.TODO()) {
		var v model.Video // not a pointer
		if err := cursor.Decode(&v); err != nil {
			return nil, err
		}
		result = append(result, &v)
	}
	return result, nil
}