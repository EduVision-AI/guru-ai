package redis

import redisclient "github.com/redis/go-redis/v9"

func NewClient(opt *redisclient.Options) *redisclient.Client {
	return redisclient.NewClient(opt)
}
