package common

import (
	"context"

	"github.com/liangdas/mqantserver/internal/logger"
	"github.com/redis/go-redis/v9"
)

var createRoomScript = string(`
    redis.call("HSET", KEYS[2],
        "useSit", ARGV[2],
        "maxSit", ARGV[3],
        "closeTime", ARGV[4],
        "lowBet", ARGV[5],
        "bankerMode", ARGV[6],
        "maxTurnRound", ARGV[7],
        "name", ARGV[8],
        "minPlayer", ARGV[9],
        "enterGold", ARGV[10],
        "password", ARGV[11]
    )

    redis.call("EXPIRE", KEYS[2], ARGV[12])

    redis.call("ZADD", KEYS[1], ARGV[4], ARGV[1])
    return 1
`)

var createRoomSha string

func loadCreateRoomScript(client *redis.Client) {
	sha, err := client.ScriptLoad(context.Background(), createRoomScript).Result()
	if err != nil {
		logger.Errorf("loadFromScript failed, err=%v", err)
		return
	}

	createRoomSha = sha
}
