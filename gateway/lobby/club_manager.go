package lobby

import (
	"sync"

	"github.com/liangdas/mqantserver/gateway/common"
)

type ClubManager struct {
	clubs map[int32]*ClubCacheInfo
	sync.RWMutex
}

func NewClubMgr() *ClubManager {
	mgr := &ClubManager{
		clubs: make(map[int32]*ClubCacheInfo),
	}
	return mgr
}

func (mgr *ClubManager) hasClub(clubId int32) bool {
	mgr.RLock()
	defer mgr.RUnlock()

	club := mgr.clubs[clubId]
	if club == nil {
		return false
	}

	return true
}

func (mgr *ClubManager) getClubByID(clubID int32) *ClubCacheInfo {
	mgr.Lock()
	defer mgr.Unlock()

	club := mgr.clubs[clubID]
	if club == nil {
		club = NewClub(clubID)
		common.LoadRoomsFromRedis(clubID)
		mgr.clubs[clubID] = club
		go club.loop()
	}

	return club
}
