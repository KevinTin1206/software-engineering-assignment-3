package holdem

import (
	"fmt"
	"math/rand"
	"strings"
)

const (
	maxPlayers     = 10
	cardsPerPlayer = 2
	boardSize      = 5
	deckSize       = 52
	trials         = 10_000
	seed           = 42
)

// Card uses a two-character code, for example AH (ace of hearts) or TC (ten of clubs).
type Card string

// Talon contains the visible board and the stock of cards available to draw.
type Talon struct {
	// Board holds zero, three, four or five already revealed cards.
	Board []Card
	// With a nil Stock, the standard deck is used with the known cards removed.
	Stock []Card
}

// CalcWinProb estimates the chance of beating every opponent with flat hand storage.
// noOfPlayers includes the player whose cards are given. Ties count as zero wins.
func CalcWinProb(playerCards [2]Card, talon Talon, noOfPlayers int) (float64, error) {
	return simulateWinProb(playerCards, talon, noOfPlayers, new(flatHands))
}

// CalcWinProb2D runs the same simulation with two-dimensional hand storage.
func CalcWinProb2D(playerCards [2]Card, talon Talon, noOfPlayers int) (float64, error) {
	return simulateWinProb(playerCards, talon, noOfPlayers, new(matrixHands))
}

type handStorage interface {
	set(player int, hand [cardsPerPlayer]cardID)
	get(player int) [cardsPerPlayer]cardID
}

type flatHands [maxPlayers * cardsPerPlayer]cardID

func (hands *flatHands) set(player int, hand [cardsPerPlayer]cardID) {
	first := player * cardsPerPlayer
	copy(hands[first:first+cardsPerPlayer], hand[:])
}

func (hands *flatHands) get(player int) [cardsPerPlayer]cardID {
	first := player * cardsPerPlayer
	return [cardsPerPlayer]cardID(hands[first : first+cardsPerPlayer])
}

type matrixHands [maxPlayers][cardsPerPlayer]cardID

func (hands *matrixHands) set(player int, hand [cardsPerPlayer]cardID) {
	hands[player] = hand
}

func (hands *matrixHands) get(player int) [cardsPerPlayer]cardID {
	return hands[player]
}

func simulateWinProb(playerCards [2]Card, talon Talon, noOfPlayers int, hands handStorage) (float64, error) {
	if noOfPlayers < 2 || noOfPlayers > maxPlayers {
		return 0, fmt.Errorf("player count must be between 2 and %d", maxPlayers)
	}
	boardCount := len(talon.Board)
	if boardCount != 0 && (boardCount < 3 || boardCount > boardSize) {
		return 0, fmt.Errorf("the board must have 0, 3, 4 or 5 cards")
	}

	var seen [deckSize]bool
	var hero [cardsPerPlayer]cardID
	if err := readCards(hero[:], playerCards[:], &seen); err != nil {
		return 0, err
	}
	var board [boardSize]cardID
	if err := readCards(board[:], talon.Board, &seen); err != nil {
		return 0, err
	}

	stock, err := makeStock(talon.Stock, &seen)
	if err != nil {
		return 0, err
	}
	missingBoard := boardSize - boardCount
	drawCount := missingBoard + (noOfPlayers-1)*cardsPerPlayer
	if len(stock) < drawCount {
		return 0, fmt.Errorf("the stock needs at least %d cards, got %d", drawCount, len(stock))
	}

	hands.set(0, hero)
	rng := rand.New(rand.NewSource(seed))
	wins := 0
	for range trials {
		// A partial Fisher-Yates shuffle draws a uniform prefix without replacement.
		for i := 0; i < drawCount; i++ {
			other := i + rng.Intn(len(stock)-i)
			stock[i], stock[other] = stock[other], stock[i]
		}

		copy(board[boardCount:], stock[:missingBoard])
		for player := 1; player < noOfPlayers; player++ {
			first := missingBoard + (player-1)*cardsPerPlayer
			hands.set(player, [cardsPerPlayer]cardID(stock[first:first+cardsPerPlayer]))
		}
		if winsOutright(hands, board, noOfPlayers) {
			wins++
		}
	}
	return float64(wins) / trials, nil
}

func winsOutright(hands handStorage, board [boardSize]cardID, noOfPlayers int) bool {
	heroRank := rankSeven(hands.get(0), board)
	for player := 1; player < noOfPlayers; player++ {
		if rankSeven(hands.get(player), board) >= heroRank {
			return false
		}
	}
	return true
}

func makeStock(codes []Card, seen *[deckSize]bool) ([]cardID, error) {
	if codes != nil {
		if len(codes) > deckSize {
			return nil, fmt.Errorf("the stock cannot have more than %d cards", deckSize)
		}
		stock := make([]cardID, len(codes))
		if err := readCards(stock, codes, seen); err != nil {
			return nil, err
		}
		return stock, nil
	}

	stock := make([]cardID, 0, deckSize)
	for id, present := range seen {
		if !present {
			stock = append(stock, cardID(id))
		}
	}
	return stock, nil
}

func readCards(target []cardID, codes []Card, seen *[deckSize]bool) error {
	for i, code := range codes {
		id, err := parseCard(code)
		if err != nil {
			return err
		}
		if seen[id] {
			return fmt.Errorf("duplicate card: %s", code)
		}
		seen[id] = true
		target[i] = id
	}
	return nil
}

// cardID is a number from 0 to 51, grouped by rank and then by suit.
type cardID uint8

func parseCard(code Card) (cardID, error) {
	if len(code) == 2 {
		rank := strings.IndexByte("23456789TJQKA", code[0])
		suit := strings.IndexByte("CDHS", code[1])
		if rank >= 0 && suit >= 0 {
			return cardID(rank*4 + suit), nil
		}
	}
	return 0, fmt.Errorf("invalid card code: %q", code)
}
