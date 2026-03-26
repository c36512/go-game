package niuniu

import (
	"math/rand"
	"testing"
)

func init() {
}

// ========== 随机生成牌 ==========

func randomCard() Card {
	return Card{
		Suit: Suit(rand.Intn(4) + 1),
		Rank: Rank(rand.Intn(13) + 1),
	}
}

// 生成随机手牌（5 张牌，不重复）
func randomHand() []Card {
	cards := make([]Card, 0, 5)
	exist := map[int16]bool{}
	for len(cards) < 5 {
		c := randomCard()
		key := int16(c.Rank)<<8 | int16(c.Suit)
		if !exist[key] {
			exist[key] = true
			cards = append(cards, c)
		}
	}
	return cards
}

// ========== 特定牌型生成 ==========

// 牛1~9
func randomNormalNiu(targetNiu NiuType) []Card {
	for {
		hand := randomHand()
		_, niu := calcNormalNiu(hand)
		if niu == targetNiu {
			return hand
		}
	}
}

// 牛牛
func randomNiuNiu() []Card {
	for {
		hand := randomHand()
		_, niuType := CalcNiuType(hand)
		if niuType == NIU_NIU {
			return hand
		}
	}
}

// 五花牛
func randomFiveFlower() []Card {
	for {
		cards := make([]Card, 5)
		for i := 0; i < 5; i++ {
			cards[i] = Card{
				Suit: Suit(rand.Intn(4) + 1),
				Rank: Rank(rand.Intn(3) + 11), // J, Q, K
			}
		}
		if isFiveFlower(cards) {
			return cards
		}
	}
}

// 五小牛
func randomFiveSmall() []Card {
	for {
		cards := make([]Card, 5)
		sum := 0
		for i := 0; i < 5; i++ {
			r := Rank(rand.Intn(4) + 1) // A~4
			cards[i] = Card{Suit: Suit(rand.Intn(4) + 1), Rank: r}
			sum += cardValue(r)
		}
		if sum <= 10 {
			return cards
		}
	}
}

// 炸弹
func randomBomb() []Card {
	rank := Rank(rand.Intn(13) + 1)
	suits := []Suit{DIAMOND, CLUB, HEART, SPADE}
	cards := make([]Card, 5)
	// 四张相同点数
	for i := 0; i < 4; i++ {
		cards[i] = Card{Suit: suits[i], Rank: rank}
	}
	// 第五张随机不同牌
	for {
		c := randomCard()
		if c.Rank != rank {
			cards[4] = c
			break
		}
	}
	return cards
}

// ========== 随机单元测试 ==========

func TestCalcNiuTypeRandomDistribution(t *testing.T) {
	const numPerType = 50

	for i := 1; i <= 9; i++ {
		for j := 0; j < numPerType; j++ {
			hand := randomNormalNiu(NiuType(i))
			_, niu := CalcNiuType(hand)
			if niu != NiuType(i) {
				t.Errorf("NormalNiu %d failed, got %v, hand: %+v", i, niu, hand)
			}
		}
	}

	// 牛牛
	for i := 0; i < numPerType; i++ {
		hand := randomNiuNiu()
		_, niu := CalcNiuType(hand)
		if niu != NIU_NIU {
			t.Errorf("NiuNiu failed, got %v, hand: %+v", niu, hand)
		}
	}

	// 五花牛
	for i := 0; i < numPerType; i++ {
		hand := randomFiveFlower()
		_, niu := CalcNiuType(hand)
		if niu != FIVE_FLOWER {
			t.Errorf("FiveFlower failed, got %v, hand: %+v", niu, hand)
		}
	}

	// 五小牛
	for i := 0; i < numPerType; i++ {
		hand := randomFiveSmall()
		_, niu := CalcNiuType(hand)
		if niu != FIVE_SMALL {
			t.Errorf("FiveSmall failed, got %v, hand: %+v", niu, hand)
		}
	}

	// 炸弹
	for i := 0; i < numPerType; i++ {
		hand := randomBomb()
		_, niu := CalcNiuType(hand)
		if niu != BOMB {
			t.Errorf("Bomb failed, got %v, hand: %+v", niu, hand)
		}
	}
}

// ========== 随机 Benchmark ==========

func BenchmarkCalcNiuTypeRandomDistribution(b *testing.B) {
	hands := make([][]Card, 0, 1000)
	for i := 0; i < 100; i++ {
		hands = append(hands, randomNormalNiu(NIU_1))
		hands = append(hands, randomNormalNiu(NIU_5))
		hands = append(hands, randomNiuNiu())
		hands = append(hands, randomFiveFlower())
		hands = append(hands, randomFiveSmall())
		hands = append(hands, randomBomb())
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		CalcNiuType(hands[i%len(hands)])
	}
}
