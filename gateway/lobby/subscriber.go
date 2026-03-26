package lobby

import (
	"context"
	"encoding/json"

	"github.com/liangdas/mqantserver/gateway/common"
	"github.com/liangdas/mqantserver/internal/logger"
	"github.com/redis/go-redis/v9"
)

func SubscribeClubEvents(ctx context.Context, rdb *redis.Client) {
	pubsub := rdb.PSubscribe(ctx, "club_event:*")
	ch := pubsub.Channel()

	for msg := range ch {
		event := &common.ClubRoomEvent{}
		if err := json.Unmarshal([]byte(msg.Payload), event); err != nil {
			logger.Errorf("unmarshal failed, err=%v", err)
			continue
		}

		if !clubMgr.hasClub(event.ClubID) {
			continue
		}
		club := clubMgr.getClubByID(event.ClubID)
		club.pushEvent(event)
	}
}
