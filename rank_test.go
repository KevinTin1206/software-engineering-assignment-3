package holdem

import "testing"

func TestRankFiveTiebreakers(t *testing.T) {
	tests := []struct {
		name   string
		better [5]Card
		worse  [5]Card
	}{
		{"six-high straight beats five-high straight",
			[5]Card{"2D", "3H", "4S", "5C", "6H"},
			[5]Card{"AS", "2C", "3D", "4H", "5S"}},
		{"five-high straight beats three of a kind",
			[5]Card{"AS", "2C", "3D", "4H", "5S"},
			[5]Card{"KD", "KH", "KS", "6C", "3H"}},
		{"third kicker decides a pair",
			[5]Card{"AC", "AD", "KH", "QS", "9D"},
			[5]Card{"AH", "AS", "KC", "QD", "8H"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			better := rankFive(testHand(t, test.better))
			worse := rankFive(testHand(t, test.worse))
			if better <= worse {
				t.Fatalf("expected %v to beat %v", test.better, test.worse)
			}
		})
	}
}

func testHand(t *testing.T, cards [5]Card) [5]cardID {
	t.Helper()
	var hand [5]cardID
	for i, card := range cards {
		id, err := parseCard(card)
		if err != nil {
			t.Fatal(err)
		}
		hand[i] = id
	}
	return hand
}
