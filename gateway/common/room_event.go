package common

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/liangdas/mqantserver/internal/logger"
	"github.com/redis/go-redis/v9"
)

type EventPublisher struct {
	rdb       *redis.Client
	mu        sync.Mutex
	createMap map[string]*ClubRoomEvent
	updateMap map[string]*ClubRoomEvent
	deleteMap map[string]*ClubRoomEvent
}

func InitEventPublisher(rdb *redis.Client) {
	if RoomPublisher != nil {
		return
	}
	p := &EventPublisher{
		rdb:       rdb,
		updateMap: make(map[string]*ClubRoomEvent),
		createMap: make(map[string]*ClubRoomEvent),
		deleteMap: make(map[string]*ClubRoomEvent),
	}

	loadCreateRoomScript(RedisMap["lobby"].Client)
	RoomPublisher = p

	go p.loop()
}

func (p *EventPublisher) loop() {
	tick := time.NewTicker(time.Second * 10)
	for range tick.C {
		p.mu.Lock()
		client := RedisMap["lobby"].Client
		ctx := context.Background()
		for _, event := range p.createMap {
			clubKey := GetNiuNiuClubKey(event.ClubID)
			roomKey := GetNiuNiuRoomKey(event.RoomID)
			cmd := client.EvalSha(ctx,
				createRoomSha,
				[]string{clubKey, roomKey},
				event.Data["roomId"],
				event.Data["useSit"],
				event.Data["maxSit"],
				event.Data["closeTime"],
				event.Data["lowBet"],
				event.Data["bankerMode"],
				event.Data["maxTurnRound"],
				event.Data["name"],
				event.Data["minPlayer"],
				event.Data["enterGold"],
				event.Data["password"],
				event.Data["ttl"],
			)
			if cmd.Err() != nil {
				logger.Errorf("UpdateRedis Failed, cmd=%v, err=%v", cmd.String(), cmd.Err())
				continue
			}
			data, _ := json.Marshal(event)
			channel := fmt.Sprintf("club_event:%d", event.ClubID)
			intCmd := p.rdb.Publish(context.Background(), channel, data)
			if intCmd.Err() != nil {
				logger.Errorf("Publish Failed, cmd=%v, err=%v", intCmd.String(), intCmd.Err())
				continue
			}
		}

		for _, event := range p.deleteMap {
			data, _ := json.Marshal(event)
			channel := fmt.Sprintf("club_event:%d", event.ClubID)
			intCmd := p.rdb.Publish(context.Background(), channel, data)
			if intCmd.Err() != nil {
				logger.Errorf("Publish Failed, cmd=%v, err=%v", intCmd.String(), intCmd.Err())
				continue
			}
		}

		for _, event := range p.updateMap {
			roomKey := GetNiuNiuRoomKey(event.RoomID)
			args := make([]interface{}, 0)
			for k, v := range event.Data {
				args = append(args, k, v)
			}
			cmd := client.HMSet(ctx, roomKey, args...)
			if cmd.Err() != nil {
				logger.Errorf("HMSet Failed, cmd=%v, err=%v", cmd.String(), cmd.Err())
				continue
			}

			data, _ := json.Marshal(event)
			channel := fmt.Sprintf("club_event:%d", event.ClubID)
			intCmd := p.rdb.Publish(context.Background(), channel, data)
			if intCmd.Err() != nil {
				logger.Errorf("Publish Failed, cmd=%v, err=%v", intCmd.String(), intCmd.Err())
				continue
			}
		}
		clear(p.createMap)
		clear(p.updateMap)
		clear(p.deleteMap)
		p.mu.Unlock()
	}
}

func (p *EventPublisher) Publish(event *ClubRoomEvent) {
	p.mu.Lock()
	defer p.mu.Unlock()
	switch event.Type {
	case "room_create":
		p.createMap[event.RoomID] = event
	case "room_delete":
		p.deleteMap[event.RoomID] = event
	default:
		if oldEvent, ok := p.createMap[event.RoomID]; ok {
			for k, v := range event.Data {
				oldEvent.Data[k] = v
			}

			return
		}

		if oldEvent, ok := p.updateMap[event.RoomID]; ok {
			for k, v := range event.Data {
				oldEvent.Data[k] = v
			}

			return
		}
		p.updateMap[event.RoomID] = event
	}
}
