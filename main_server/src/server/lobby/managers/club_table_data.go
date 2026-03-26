package managers

import (
	"encoding/json"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"server/utilities/redis_data"

	"github.com/name5566/leaf/log"
)

type clubTableRecord struct {
	TableID string
	Data    map[string]interface{}
}

type tableScreen struct {
	ArrChipLevel    [][]float64 `json:"arrChipLevel"`
	ArrPlayerCnt    [][]float64 `json:"arrPlayerCnt"`
	IsForceBlind    bool        `json:"isForceBlind"`
	IsAOF           bool        `json:"isAOF"`
	IsOpenInsure    bool        `json:"isOpenInsure"`
	IsVacancy       bool        `json:"isVacancy"`
	IsOnlyPlayByIOS bool        `json:"isOnlyPlayByIOS"`
	IsGPSLimit      bool        `json:"isGPSLimit"`
	IsIPLimit       bool        `json:"isIPLimit"`
}

type gameTableSortItem struct {
	JSON    string
	HasUser bool
	UseTime int
	TableID string
}

// GetClubGameTableList 获取俱乐部牌桌列表（迁移自 cservice ClubS:GetGameTableList/GetTableList）
func GetClubGameTableList(clubId, tableIndex, count, gameId int, screenRaw string, userId int) ([]string, []string, error) {
	tables := loadClubTableRecords(clubId)
	if len(tables) == 0 {
		return make([]string, 0), make([]string, 0), nil
	}

	if gameId == 0 {
		screen, err := parseTableScreen(screenRaw)
		if err != nil {
			log.Error("My: GetClubGameTableList 解析 screen 失败 gameId=0 clubId=%d err=%v", clubId, err)
			return make([]string, 0), make([]string, 0), err
		}
		return getTableList(tables, tableIndex, count, userId, screen), nil, nil
	}

	screen, err := parseTableScreen(screenRaw)
	if err != nil {
		log.Error("My: GetClubGameTableList 解析 screen 失败 gameId=%d clubId=%d err=%v", gameId, clubId, err)
		return make([]string, 0), make([]string, 0), err
	}
	return getGameTableList(tables, gameId, userId, screen), nil, nil
}

func getTableList(tables []clubTableRecord, tableIndex, count, userId int, screen *tableScreen) []string {
	if count <= 0 {
		count = 10
	}

	arrTableInfo := make([]string, 0, count)
	for _, table := range tables {
		isSucceed := true
		nTableIndex := getInt(table.Data["nTableIndex"], 0)
		if !(tableIndex == 0 || nTableIndex < tableIndex) {
			continue
		}
		if isTableServerMaintenance(table.TableID) {
			continue
		}

		if screen != nil {
			if screen.IsVacancy {
				if getInt(table.Data["nNowCnt"], 0) == getInt(table.Data["nCapacity"], 0) {
					isSucceed = false
				}
			}

			if isSucceed && len(screen.ArrChipLevel) > 0 {
				nChip := getFloat(table.Data["nSmallBlind"], 0)
				if !inAnyRange(nChip, screen.ArrChipLevel) {
					isSucceed = false
				}
			}
		}

		if isSucceed && !isOpenGameID(getInt(table.Data["nGameId"], 0)) {
			isSucceed = false
		}

		if isSucceed {
			protoTable := buildProtoTableInfo(table.Data, userId)
			sTableInfo, err := json.Marshal(protoTable)
			if err != nil {
				continue
			}
			arrTableInfo = append(arrTableInfo, string(sTableInfo))
			if len(arrTableInfo) >= count {
				break
			}
		}
	}
	return arrTableInfo
}

func getGameTableList(tables []clubTableRecord, gameId, userId int, screen *tableScreen) []string {
	arrIndex := make([]clubTableRecord, 0, len(tables))
	for _, table := range tables {
		if getInt(table.Data["nGameId"], 0) == gameId && !isTableServerMaintenance(table.TableID) {
			arrIndex = append(arrIndex, table)
		}
	}

	if screen != nil {
		arrFiltered := make([]clubTableRecord, 0, len(arrIndex))
		for _, table := range arrIndex {
			isSucceed := true
			nChip := getFloat(table.Data["nSmallBlind"], 0)
			if gameId == 175 {
				nChip = getFloat(table.Data["nPreAnte"], nChip)
			}
			isOpenInsure := int(math.Floor(getFloat(table.Data["nInsureMode"], 0))) != 0

			if screen.IsVacancy && getInt(table.Data["nNowCnt"], 0) == getInt(table.Data["nCapacity"], 0) {
				isSucceed = false
			}
			if isSucceed && len(screen.ArrChipLevel) > 0 && !inAnyRange(nChip, screen.ArrChipLevel) {
				isSucceed = false
			}
			if isSucceed && len(screen.ArrPlayerCnt) > 0 {
				nCapacity := float64(getInt(table.Data["nCapacity"], 0))
				if !inAnyRange(nCapacity, screen.ArrPlayerCnt) {
					isSucceed = false
				}
			}
			if isSucceed && getInt(table.Data["nIsShow"], 1) == 0 {
				isSucceed = false
			}
			if isSucceed && screen.IsAOF && !getBool(table.Data["isAOF"], false) {
				isSucceed = false
			}
			if isSucceed && screen.IsOpenInsure && !isOpenInsure {
				isSucceed = false
			}
			if isSucceed && screen.IsForceBlind && !getBool(table.Data["isForceBlind"], false) {
				isSucceed = false
			}
			if isSucceed && screen.IsOnlyPlayByIOS && !getBool(table.Data["isOnlyPlayByIOS"], false) {
				isSucceed = false
			}
			if isSucceed && screen.IsGPSLimit && !getBool(table.Data["isGPSLimit"], false) {
				isSucceed = false
			}
			if isSucceed && screen.IsIPLimit && !getBool(table.Data["isIPLimit"], false) {
				isSucceed = false
			}
			if isSucceed && !isOpenGameID(getInt(table.Data["nGameId"], 0)) {
				isSucceed = false
			}
			if isSucceed {
				arrFiltered = append(arrFiltered, table)
			}
		}
		arrIndex = arrFiltered
	}

	tempTables := make([]gameTableSortItem, 0, len(arrIndex))
	for _, table := range arrIndex {
		protoTable := buildProtoTableInfo(table.Data, userId)
		sittedList := getIntSlice(protoTable["nSittedList"])
		userInTable := containsInt(sittedList, userId)
		if userInTable {
			protoTable["isGameing"] = 1
		}
		sTableInfo, err := json.Marshal(protoTable)
		if err != nil {
			continue
		}
		tempTables = append(tempTables, gameTableSortItem{
			JSON:    string(sTableInfo),
			HasUser: userInTable,
			UseTime: getInt(protoTable["nUseTime"], 0),
			TableID: getString(protoTable["sTableId"], ""),
		})
	}

	sort.Slice(tempTables, func(i, j int) bool {
		if tempTables[i].HasUser != tempTables[j].HasUser {
			return tempTables[i].HasUser
		}
		return tempTables[i].UseTime < tempTables[j].UseTime
	})

	arrTableInfo := make([]string, 0, len(tempTables))
	for _, item := range tempTables {
		arrTableInfo = append(arrTableInfo, item.JSON)
	}
	return arrTableInfo
}

func buildProtoTableInfo(table map[string]interface{}, userId int) map[string]interface{} {
	now := time.Now().Unix()
	gameId := getInt(table["nGameId"], 0)

	protoTable := map[string]interface{}{
		"nTableIndex":     getInt(table["nTableIndex"], 0),
		"sTableId":        getString(table["sTableId"], ""),
		"nGameId":         gameId,
		"sTableName":      getString(table["sTableName"], ""),
		"nClubId":         getInt(table["nClubId"], 0),
		"nNowCnt":         getInt(table["nNowCnt"], 0),
		"nOpentime":       getInt(table["nOpentime"], 0),
		"nLiveUserID":     getInt(table["nLiveUserID"], 0),
		"nKeepTime":       getInt(table["nKeepTime"], 0),
		"nCapacity":       getInt(table["nCapacity"], 0),
		"nGoldType":       getInt(table["nGoldType"], 0),
		"nTableStatus":    getInt(table["nTableStatus"], 0),
		"isGameing":       getInt(table["isGameing"], 0),
		"nSittedList":     getIntSlice(table["nSittedList"]),
		"isAOF":           getBool(table["isAOF"], false),
		"nInsureMode":     int(math.Floor(getFloat(table["nInsureMode"], 0))),
		"nBuyMin":         getFloat(table["nBuyMin"], getFloat(table["nTakeInMin"], 0)),
		"nBuyMax":         getFloat(table["nBuyMax"], getFloat(table["nTakeInMax"], 0)),
		"nStartAtLeast":   getInt(table["nStartAtLeast"], 2),
		"nTabkeOutOdd":    getFloat(table["nTabkeOutOdd"], 2),
		"nIsPerson":       getInt(table["nIsPerson"], 0),
		"nSmallBlind":     getFloat(table["nSmallBlind"], 0),
		"nBigBlind":       getFloat(table["nBigBlind"], 0),
		"nPreAnte":        getFloat(table["nPreAnte"], getFloat(table["nSmallBlind"], 0)),
		"nZhuaTou":        getInt(table["nZhuaTou"], 0),
		"isDPreAnte":      getBool(table["isDPreAnte"], false),
		"preAnteOdd":      getFloat(table["preAnteOdd"], 2),
		"isForceBlind":    getBool(table["isForceBlind"], false),
		"isOnlyPlayByIOS": getBool(table["isOnlyPlayByIOS"], false),
		"isGPSLimit":      getBool(table["isGPSLimit"], false),
		"isIPLimit":       getBool(table["isIPLimit"], false),
		"nBaseScore":      getFloat(table["nBaseScore"], 0),
	}

	// 牌桌已过去的时间
	keepTime := getInt(table["nKeepTime"], 0)
	if keepTime != -1 {
		openTime := int64(getInt(table["nOpentime"], 0))
		suspendStopTime := int64(getInt(table["nSuspendStopTime"], 0))
		if getInt(table["nTableStatus"], 0) == 1 {
			stopTimeTemp := int64(getInt(table["nStopTimeTemp"], -1))
			if stopTimeTemp > 0 {
				protoTable["nUseTime"] = int(stopTimeTemp - openTime - suspendStopTime)
			} else if openTime > 0 {
				protoTable["nUseTime"] = int(now - openTime - suspendStopTime)
			}
		} else if openTime > 0 {
			protoTable["nUseTime"] = int(now - openTime - suspendStopTime)
		}
	}

	// 检查用户是否在该桌中，设置 isGameing
	if containsInt(getIntSlice(protoTable["nSittedList"]), userId) {
		protoTable["isGameing"] = 1
	}

	return protoTable
}

func parseTableScreen(screenRaw string) (*tableScreen, error) {
	if strings.TrimSpace(screenRaw) == "" {
		return nil, nil
	}
	var screen tableScreen
	if err := json.Unmarshal([]byte(screenRaw), &screen); err != nil {
		return nil, err
	}
	return &screen, nil
}

func loadClubTableRecords(clubId int) []clubTableRecord {
	tableMap := redis_data.GetAllClubTableInfo(clubId)
	if len(tableMap) == 0 {
		return make([]clubTableRecord, 0)
	}

	records := make([]clubTableRecord, 0, len(tableMap))
	for tableID, tableInfo := range tableMap {
		if tableInfo == "" {
			continue
		}
		var data map[string]interface{}
		if err := json.Unmarshal([]byte(tableInfo), &data); err != nil {
			log.Error("My: loadClubTableRecords 解析 tableInfo 失败 clubId=%d tableId=%s err=%v", clubId, tableID, err)
			continue
		}
		if _, ok := data["sTableId"]; !ok {
			data["sTableId"] = tableID
		}
		if _, ok := data["nClubId"]; !ok {
			data["nClubId"] = clubId
		}
		records = append(records, clubTableRecord{
			TableID: tableID,
			Data:    data,
		})
	}

	sort.Slice(records, func(i, j int) bool {
		iTableIndex := getInt(records[i].Data["nTableIndex"], -1)
		jTableIndex := getInt(records[j].Data["nTableIndex"], -1)
		if iTableIndex >= 0 && jTableIndex >= 0 && iTableIndex != jTableIndex {
			return iTableIndex > jTableIndex
		}

		iOpen := getInt(records[i].Data["nOpentime"], 0)
		jOpen := getInt(records[j].Data["nOpentime"], 0)
		if iOpen != jOpen {
			return iOpen > jOpen
		}

		return records[i].TableID > records[j].TableID
	})

	// 如果缺少 nTableIndex，按当前排序生成一个可分页的临时 index
	total := len(records)
	for idx := range records {
		if getInt(records[idx].Data["nTableIndex"], 0) <= 0 {
			records[idx].Data["nTableIndex"] = total - idx
		}
	}

	return records
}

func isTableServerMaintenance(tableID string) bool {
	parts := strings.SplitN(tableID, "#", 2)
	if len(parts) < 2 {
		return false
	}
	serverId, err := strconv.Atoi(parts[0])
	if err != nil {
		return false
	}
	return redis_data.GetServerState(serverId) == 2
}

func isOpenGameID(_ int) bool {
	// cservice 当前实现始终返回 true，保留一致行为
	return true
}

func inAnyRange(value float64, ranges [][]float64) bool {
	for _, r := range ranges {
		if len(r) < 2 {
			continue
		}
		min, max := r[0], r[1]
		if min > max {
			min, max = max, min
		}
		if value >= min && value <= max {
			return true
		}
	}
	return false
}

func getString(v interface{}, defaultVal string) string {
	switch value := v.(type) {
	case string:
		return value
	}
	return defaultVal
}

func getInt(v interface{}, defaultVal int) int {
	switch value := v.(type) {
	case float64:
		return int(value)
	case float32:
		return int(value)
	case int:
		return value
	case int64:
		return int(value)
	case int32:
		return int(value)
	case json.Number:
		if i, err := value.Int64(); err == nil {
			return int(i)
		}
	case string:
		if i, err := strconv.Atoi(value); err == nil {
			return i
		}
	}
	return defaultVal
}

func getFloat(v interface{}, defaultVal float64) float64 {
	switch value := v.(type) {
	case float64:
		return value
	case float32:
		return float64(value)
	case int:
		return float64(value)
	case int64:
		return float64(value)
	case int32:
		return float64(value)
	case json.Number:
		if f, err := value.Float64(); err == nil {
			return f
		}
	case string:
		if f, err := strconv.ParseFloat(value, 64); err == nil {
			return f
		}
	}
	return defaultVal
}

func getBool(v interface{}, defaultVal bool) bool {
	switch value := v.(type) {
	case bool:
		return value
	case float64:
		return int(value) == 1
	case int:
		return value == 1
	case string:
		lower := strings.ToLower(value)
		return lower == "true" || lower == "1"
	}
	return defaultVal
}

func getIntSlice(v interface{}) []int {
	result := make([]int, 0)
	switch value := v.(type) {
	case []interface{}:
		for _, item := range value {
			result = append(result, getInt(item, 0))
		}
	case []int:
		return value
	case map[string]interface{}:
		for _, item := range value {
			result = append(result, getInt(item, 0))
		}
	}
	return result
}

func containsInt(arr []int, target int) bool {
	for _, n := range arr {
		if n == target {
			return true
		}
	}
	return false
}
