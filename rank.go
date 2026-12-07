package holdem

const (
	highCard = iota
	onePair
	twoPair
	threeOfAKind
	straight
	flush
	fullHouse
	fourOfAKind
	straightFlush
)

func rankSeven(hand [cardsPerPlayer]cardID, board [boardSize]cardID) uint32 {
	cards := [7]cardID{hand[0], hand[1], board[0], board[1], board[2], board[3], board[4]}
	var best uint32
	// Each way of omitting two cards leaves one of the 21 five-card hands.
	for first := 0; first < len(cards)-1; first++ {
		for second := first + 1; second < len(cards); second++ {
			var five [5]cardID
			n := 0
			for i, card := range cards {
				if i != first && i != second {
					five[n] = card
					n++
				}
			}
			best = max(best, rankFive(five))
		}
	}
	return best
}

func rankFive(cards [5]cardID) uint32 {
	var counts [15]uint8
	suit := cards[0] % 4
	sameSuit := true
	for _, card := range cards {
		counts[card/4+2]++
		sameSuit = sameSuit && card%4 == suit
	}

	var ranks, singles [5]uint8
	var pairRanks [2]uint8
	var triple, quad uint8
	distinct, nSingles, nPairs := 0, 0, 0
	for rank := uint8(14); rank >= 2; rank-- {
		count := counts[rank]
		if count == 0 {
			continue
		}
		ranks[distinct] = rank
		distinct++
		switch count {
		case 4:
			quad = rank
		case 3:
			triple = rank
		case 2:
			pairRanks[nPairs] = rank
			nPairs++
		case 1:
			singles[nSingles] = rank
			nSingles++
		}
	}

	var straightHigh uint8
	if distinct == 5 {
		if ranks[0]-ranks[4] == 4 {
			straightHigh = ranks[0]
		} else if ranks == [5]uint8{14, 5, 4, 3, 2} {
			straightHigh = 5
		}
	}

	switch {
	case sameSuit && straightHigh != 0:
		return rankValue(straightFlush, straightHigh)
	case quad != 0:
		return rankValue(fourOfAKind, quad, singles[0])
	case triple != 0 && nPairs == 1:
		return rankValue(fullHouse, triple, pairRanks[0])
	case sameSuit:
		return rankValue(flush, ranks[:]...)
	case straightHigh != 0:
		return rankValue(straight, straightHigh)
	case triple != 0:
		return rankValue(threeOfAKind, triple, singles[0], singles[1])
	case nPairs == 2:
		return rankValue(twoPair, pairRanks[0], pairRanks[1], singles[0])
	case nPairs == 1:
		return rankValue(onePair, pairRanks[0], singles[0], singles[1], singles[2])
	default:
		return rankValue(highCard, ranks[:]...)
	}
}

// The category sits above five four-bit slots for tie-break ranks. This
// layout lets us compare hands by comparing the scores as integers.
func rankValue(category uint32, tiebreakers ...uint8) uint32 {
	value := category << 20
	for i, rank := range tiebreakers {
		value |= uint32(rank) << (16 - 4*i)
	}
	return value
}
