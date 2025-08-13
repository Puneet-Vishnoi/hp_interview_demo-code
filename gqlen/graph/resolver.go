package graph

import (
	"github.com/Puneet-Vishnoi/graphql-server/graph/model"
	"github.com/Puneet-Vishnoi/graphql-server/repository"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require here.

//go:generate go run github.com/99designs/gqlgen generate

type Resolver struct{
	videos []*model.Video
	VideoRepo repository.VideoRepository
}
