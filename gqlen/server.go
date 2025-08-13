package main

import (
	"os"

	"github.com/Puneet-Vishnoi/graphql-server/http"
	"github.com/Puneet-Vishnoi/graphql-server/middleware"
	"github.com/gin-gonic/gin"
)

const defaultPort = "8080"

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	server := gin.Default()
	// server.Use(middleware.BsicAuth())

	server.GET("/", http.PlaygroundHandler())
	server.POST("/query", middleware.AuthorizeJWT(), http.GraphQLHandler())
	server.Run(":" + port)

	/*
		srv := handler.New(graph.NewExecutableSchema(graph.Config{Resolvers: &graph.Resolver{VideoRepo: videoRepo}}))

		srv.AddTransport(transport.Options{})
		srv.AddTransport(transport.GET{})
		srv.AddTransport(transport.POST{})

		srv.SetQueryCache(lru.New[*ast.QueryDocument](1000))

		srv.Use(extension.Introspection{})
		srv.Use(extension.AutomaticPersistedQuery{
			Cache: lru.New[string](100),
		})

		http.Handle("/", playground.Handler("GraphQL playground", "/query"))
		http.Handle("/query", srv)

		log.Printf("connect to http://localhost:%s/ for GraphQL playground", port)
		log.Fatal(http.ListenAndServe(":"+port, nil))

	*/
}
