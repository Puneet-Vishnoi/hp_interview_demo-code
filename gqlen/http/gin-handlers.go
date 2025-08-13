package http

import (
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/Puneet-Vishnoi/graphql-server/graph"
	"github.com/Puneet-Vishnoi/graphql-server/repository"
	"github.com/gin-gonic/gin"
)

func PlaygroundHandler() gin.HandlerFunc{
	h:= playground.Handler("GraphQL playground", "/query")
	return func (c *gin.Context){
		h.ServeHTTP(c.Writer, c.Request)
	}
}

func GraphQLHandler() gin.HandlerFunc {
	repo := repository.New()

	srv := handler.New(
		graph.NewExecutableSchema(
			graph.Config{
				Resolvers: &graph.Resolver{
					VideoRepo: repo,
				},
			},
		),
	)
// Add common transports
srv.AddTransport(transport.POST{})
srv.AddTransport(transport.GET{})
srv.AddTransport(transport.Options{})
// srv.AddTransport(transport.MultipartForm{})
// srv.AddTransport(transport.Websocket{
// 	KeepAlivePingInterval: 10,
// 	Upgrader: websocket.Upgrader{
// 		CheckOrigin: func(r *http.Request) bool {
// 			return true
// 		},
// 	},
// })

// // Optional: Better error logging
// srv.SetRecoverFunc(func(ctx context.Context, err interface{}) error {
// 	log.Printf("GraphQL panic: %v", err)
// 	return gqlerror.Errorf("Internal server error")
// })

	return func(c *gin.Context) {
		srv.ServeHTTP(c.Writer, c.Request)
	}
}
