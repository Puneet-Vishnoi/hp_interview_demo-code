package main

import (
	"context"
	"time"

	"github.com/Puneet-Vishnoi/testing/db"
	"github.com/Puneet-Vishnoi/testing/repo"
	"github.com/Puneet-Vishnoi/testing/utils"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db := db.Connection(ctx)
	defer db.Close(ctx)

	studentRepo := repo.NewPostgresAdapter(db)

	r := utils.SetupRouter(studentRepo)

	r.Run(":8000")
}
