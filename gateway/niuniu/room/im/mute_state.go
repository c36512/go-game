package im

import "slices"

// PackMuteUIDs 将某个玩家的静音列表打包成有序 uid 数组。
func PackMuteUIDs(voiceMute map[int64]map[int64]struct{}, uid int64) []int64 {
	uidSet := voiceMute[uid]
	if len(uidSet) == 0 {
		return nil
	}

	uids := make([]int64, 0, len(uidSet))
	for targetUID := range uidSet {
		uids = append(uids, targetUID)
	}
	slices.Sort(uids)
	return uids
}

// HasMute 判断某个玩家是否已经静音目标玩家。
func HasMute(voiceMute map[int64]map[int64]struct{}, uid, targetUID int64) bool {
	uidSet := voiceMute[uid]
	if len(uidSet) == 0 {
		return false
	}

	_, ok := uidSet[targetUID]
	return ok
}

// SetMute 在内存里设置或取消某个玩家的静音关系。
func SetMute(voiceMute map[int64]map[int64]struct{}, uid, targetUID int64, muted bool) []int64 {
	if muted {
		if voiceMute[uid] == nil {
			voiceMute[uid] = make(map[int64]struct{})
		}
		voiceMute[uid][targetUID] = struct{}{}
		return PackMuteUIDs(voiceMute, uid)
	}

	if uidSet := voiceMute[uid]; len(uidSet) > 0 {
		delete(uidSet, targetUID)
		if len(uidSet) == 0 {
			delete(voiceMute, uid)
		}
	}

	return PackMuteUIDs(voiceMute, uid)
}

// ReplaceMute 用一组 uid 覆盖某个玩家当前的静音列表。
func ReplaceMute(voiceMute map[int64]map[int64]struct{}, uid int64, targetUIDs []int64) []int64 {
	if len(targetUIDs) == 0 {
		delete(voiceMute, uid)
		return nil
	}

	uidSet := make(map[int64]struct{}, len(targetUIDs))
	for _, targetUID := range targetUIDs {
		if targetUID <= 0 || targetUID == uid {
			continue
		}
		uidSet[targetUID] = struct{}{}
	}

	if len(uidSet) == 0 {
		delete(voiceMute, uid)
		return nil
	}

	voiceMute[uid] = uidSet
	return PackMuteUIDs(voiceMute, uid)
}
