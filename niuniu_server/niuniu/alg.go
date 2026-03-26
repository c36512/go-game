package niuniu

// ========================
// 枚举定义（与你 proto 对齐）
// ========================

type Suit int32
type Rank int32
type NiuType int32

const (
	SUIT_UNKNOWN Suit = 0
	DIAMOND      Suit = 1
	CLUB         Suit = 2
	HEART        Suit = 3
	SPADE        Suit = 4
)

const (
	RANK_UNKNOWN Rank = 0
	A            Rank = 1
	TWO          Rank = 2
	THREE        Rank = 3
	FOUR         Rank = 4
	FIVE         Rank = 5
	SIX          Rank = 6
	SEVEN        Rank = 7
	EIGHT        Rank = 8
	NINE         Rank = 9
	TEN          Rank = 10
	J            Rank = 11
	Q            Rank = 12
	K            Rank = 13
)

const (
	NIU_INVALID NiuType = -1
	NIU_NONE    NiuType = 0
	NIU_1       NiuType = 1
	NIU_2       NiuType = 2
	NIU_3       NiuType = 3
	NIU_4       NiuType = 4
	NIU_5       NiuType = 5
	NIU_6       NiuType = 6
	NIU_7       NiuType = 7
	NIU_8       NiuType = 8
	NIU_9       NiuType = 9
	NIU_NIU     NiuType = 10
	BOMB        NiuType = 11
	FIVE_FLOWER NiuType = 12
	FIVE_SMALL  NiuType = 13
)

// ========================
// 基础结构
// ========================

type Card struct {
	Suit Suit
	Rank Rank
}

// ========================
// 工具函数
// ========================

// J/Q/K/10 统一按 10 计算
func cardValue(rank Rank) int {
	if rank >= TEN {
		return 10
	}
	return int(rank)
}

// 花色权重：黑 > 红 > 梅 > 方
func suitWeight(s Suit) int {
	switch s {
	case SPADE:
		return 4
	case HEART:
		return 3
	case CLUB:
		return 2
	case DIAMOND:
		return 1
	default:
		return 0
	}
}

// ========================
// 牌型判定入口
// ========================

func CalcNiuType(cards []Card) (result []Card, niuType NiuType) {
	if len(cards) != 5 {
		return []Card{}, NIU_NONE
	}

	if isFiveSmall(cards) {
		return cards, FIVE_SMALL
	}

	if isFiveFlower(cards) {
		return cards, FIVE_FLOWER
	}

	if isBomb(cards) {
		return result, BOMB
	}

	result, niuType = calcNormalNiu(cards)
	//如果无牛，那么返回原始的牌，不进行排序
	if niuType == NIU_NONE {
		return cards, niuType
	}

	return result, niuType
}

// ========================
// 特殊牌型
// ========================

func isFiveSmall(cards []Card) bool {
	sum := 0
	for _, c := range cards {
		v := cardValue(c.Rank)
		if v >= 5 {
			return false
		}
		sum += v
	}
	return sum <= 10
}

func isBomb(cards []Card) bool {
	cnt := make(map[Rank]int)
	for _, c := range cards {
		cnt[c.Rank]++
		if cnt[c.Rank] == 4 {
			return true
		}
	}
	return false
}

func isFiveFlower(cards []Card) bool {
	for _, c := range cards {
		if c.Rank < J || c.Rank > K {
			return false
		}
	}
	return true
}

// ========================
// 普通牛（组合枚举），如果有牛，返回3张加起来是10倍数的牌
// ========================

func calcNormalNiu(cards []Card) ([]Card, NiuType) {
	var v [5]int
	total := 0

	for i := 0; i < 5; i++ {
		val := cardValue(cards[i].Rank)
		v[i] = val
		total += val
	}

	best := 0

	// C(5,3) = 10 种组合
	i := 0
	j := 0
	k := 0
	niuCards := make([]Card, 3)
	for i = 0; i < 3; i++ {
		for j = i + 1; j < 4; j++ {
			s2 := v[i] + v[j]
			for k = j + 1; k < 5; k++ {
				sum3 := s2 + v[k]
				if sum3%10 != 0 {
					continue
				}

				// 剩余两张之和
				niu := (total - sum3) % 10
				if niu == 0 {
					return []Card{cards[i], cards[j], cards[k]}, NIU_NIU // 最优解，直接返回
				}
				if niu > best {
					niuCards[0], niuCards[1], niuCards[2] = cards[i], cards[j], cards[k]
					best = niu
				}
			}
		}
	}

	if best > 0 {
		return niuCards, NiuType(best)
	}
	return []Card{}, NIU_NONE
}

// ========================
// 同牌型比较（庄 vs 闲）
// ========================

// 返回值：
//
//	1  → 庄赢
//
// -1  → 闲赢
//
//	0  → 完全相等
func CompareSameNiuType(banker, player []Card, niuType NiuType) int {

	// 炸弹牛特例
	if niuType == BOMB {
		br := bombRank(banker)
		pr := bombRank(player)
		if br != pr {
			if br > pr {
				return 1
			}
			return -1
		}
		return 0
	}

	// 其它牌型：比最大单牌
	bm := maxCard(banker)
	pm := maxCard(player)

	if bm.Rank != pm.Rank {
		if bm.Rank > pm.Rank {
			return 1
		}
		return -1
	}

	bw := suitWeight(bm.Suit)
	pw := suitWeight(pm.Suit)

	if bw != pw {
		if bw > pw {
			return 1
		}
		return -1
	}

	return 0
}

// ========================
// 比较辅助函数
// ========================

func maxCard(cards []Card) Card {
	max := cards[0]
	for _, c := range cards[1:] {
		if isCardGreater(c, max) {
			max = c
		}
	}
	return max
}

func isCardGreater(a, b Card) bool {
	if a.Rank != b.Rank {
		return a.Rank > b.Rank
	}
	return suitWeight(a.Suit) > suitWeight(b.Suit)
}

func bombRank(cards []Card) Rank {
	cnt := make(map[Rank]int)
	for _, c := range cards {
		cnt[c.Rank]++
		if cnt[c.Rank] == 4 {
			return c.Rank
		}
	}
	return RANK_UNKNOWN
}
