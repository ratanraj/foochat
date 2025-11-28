package foochat

import (
	"context"

	"github.com/redis/go-redis/v9"
)

type Server struct {
	redis *redis.Client
}

func NewServer() *Server {
	redis := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	if err := redis.Ping(context.Background()).Err(); err != nil {
		panic(err)
	}
	return &Server{redis: redis}
}

func (s *Server) Join(channel, username string) {
	s.redis.SAdd(context.Background(), channel, username)
}
