package holdem

import (
	"math"
	"reflect"
	"testing"
)

var variants = []struct {
	name string
	calc func([2]Card, Talon, int) (float64, error)
}{
	{"flat", CalcWinProb},
	{"matrix", CalcWinProb2D},
}

func TestCalcWinProb(t *testing.T) {
	tests := []struct {
		name      string
		hero      [2]Card
		talon     Talon
		want      float64
		tolerance float64
	}{
		{"royal flush on the flop", [2]Card{"AS", "KS"}, Talon{
			Board: []Card{"QS", "JS", "TS"},
			Stock: []Card{"AC", "AD", "2H", "3H"},
		}, 1, 0},
		{"opponent has higher pair", [2]Card{"KH", "KD"}, Talon{
			Board: []Card{"2C", "5D", "7H", "9S", "JC"},
			Stock: []Card{"AS", "AD"},
		}, 0, 0},
		{"shared royal flush is a tie", [2]Card{"2C", "3D"}, Talon{
			Board: []Card{"AS", "KS", "QS", "JS", "TS"},
		}, 0, 0},
		{"one of three opponent hands wins", [2]Card{"KH", "KD"}, Talon{
			Board: []Card{"2C", "5D", "7H", "9S", "JC"},
			Stock: []Card{"AS", "AD", "3C"},
		}, 2.0 / 3.0, 0.02},
	}

	for _, variant := range variants {
		for _, test := range tests {
			t.Run(variant.name+"/"+test.name, func(t *testing.T) {
				got, err := variant.calc(test.hero, test.talon, 2)
				if err != nil {
					t.Fatal(err)
				}
				if math.IsNaN(got) || math.Abs(got-test.want) > test.tolerance {
					t.Fatalf("got %g, want %g ± %g", got, test.want, test.tolerance)
				}
			})
		}
	}
}

func TestVariantsAgreeAndKeepInputs(t *testing.T) {
	hero := [2]Card{"AH", "AD"}
	board := []Card{"2C", "7D", "9S"}
	stock := []Card{"AC", "AS", "2H", "7H", "9H", "TH", "JH", "QH", "KH"}
	talon := Talon{Board: board, Stock: stock}
	originalBoard := append([]Card(nil), board...)
	originalStock := append([]Card(nil), stock...)

	flat, err := CalcWinProb(hero, talon, 4)
	if err != nil {
		t.Fatal(err)
	}
	matrix, err := CalcWinProb2D(hero, talon, 4)
	if err != nil {
		t.Fatal(err)
	}
	if flat != matrix || flat <= 0 || flat >= 1 {
		t.Fatalf("expected equal nontrivial probabilities, got %g and %g", flat, matrix)
	}
	if !reflect.DeepEqual(board, originalBoard) || !reflect.DeepEqual(stock, originalStock) {
		t.Fatal("simulation changed the caller's board or stock")
	}
}

func TestCalcWinProbRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name    string
		hero    [2]Card
		talon   Talon
		players int
	}{
		{"one player", [2]Card{"AH", "AD"}, Talon{}, 1},
		{"eleven players", [2]Card{"AH", "AD"}, Talon{}, 11},
		{"invalid card", [2]Card{"1H", "AD"}, Talon{}, 2},
		{"repeated card", [2]Card{"AH", "AD"}, Talon{Board: []Card{"2C", "7D", "AH"}}, 2},
		{"repeated stock card", [2]Card{"AH", "AD"}, Talon{Stock: []Card{"2C", "2C"}}, 2},
		{"two board cards", [2]Card{"AH", "AD"}, Talon{Board: []Card{"2C", "7D"}}, 2},
		{"insufficient stock", [2]Card{"AH", "AD"}, Talon{Stock: []Card{"2C"}}, 2},
	}
	for _, variant := range variants {
		for _, test := range tests {
			t.Run(variant.name+"/"+test.name, func(t *testing.T) {
				if _, err := variant.calc(test.hero, test.talon, test.players); err == nil {
					t.Fatal("expected an input error")
				}
			})
		}
	}
}

func TestStandardDeckWithTenPlayers(t *testing.T) {
	for _, variant := range variants {
		t.Run(variant.name, func(t *testing.T) {
			got, err := variant.calc([2]Card{"AH", "AD"}, Talon{}, 10)
			if err != nil {
				t.Fatal(err)
			}
			if got < 0.24 || got > 0.37 {
				t.Fatalf("AA against nine random opponents: got %g", got)
			}
		})
	}
}
