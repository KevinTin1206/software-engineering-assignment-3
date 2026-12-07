# Software Engineering · Aufgabe 3

Texas-Hold’em-Backend in Go mit zwei Varianten für die Speicherung der Handkarten. Beide Varianten schätzen die Wahrscheinlichkeit, dass der eigene Spieler beim Showdown allein gewinnt.

## Ausführen

Voraussetzung ist Go 1.23 oder neuer. Das Projekt verwendet die Go-Standardbibliothek.

```sh
go run ./cmd/demo
go run ./cmd/demo -hand "AS KS" -board "QS JS TS" -players 3
go test ./...
```

Der erste Befehl vergleicht beide Varianten mit Assen auf dem Flop gegen zwei zufällige Gegner. Der zweite Befehl zeigt einen sicheren Gewinn mit einem Royal Flush. Beide Varianten liefern dafür `1.0000`.

## Schnittstelle und Annahmen

| Parameter | Bedeutung |
| --- | --- |
| `playerCards [2]Card` | Zwei eigene Handkarten, z. B. `AH` und `AD`. Die Ränge sind `23456789TJQKA`, die Farben `CDHS`. |
| `talon Talon` | `Board` enthält die bereits sichtbaren Gemeinschaftskarten. `Stock` enthält die Karten, die noch gezogen werden können. Ohne expliziten Vorrat wird das 52-Karten-Blatt abzüglich der bekannten Karten verwendet. |
| `noOfPlayers int` | Zwei bis zehn Spieler einschließlich des eigenen Spielers. |
| Rückgabe | `float64` von 0 bis 1. Bei ungültiger Eingabe wird ein Fehler zurückgegeben. |

Die Funktion `calcWinProb` von der Tafel ist in Go als `CalcWinProb` exportiert und verwendet ein flaches Array. `CalcWinProb2D` verwendet ein zweidimensionales Array. Die Simulation ergänzt in jedem Durchlauf das Board und zieht zufällige gegnerische Handkarten aus dem Vorrat. Jede Karte kann pro Durchlauf genau einmal vorkommen. Für jeden Spieler zählt die stärkste Kombination aus fünf der sieben verfügbaren Karten. [Texas-Hold’em-Regeln](https://www.pokerstars.com/poker/learn/lesson/texas-holdem-rules/)

Die Simulation behandelt alle möglichen Ziehungen aus dem Vorrat als gleich wahrscheinlich. Ein Gleichstand zählt für die **Wahrscheinlichkeit eines alleinigen Sieges** als null Siege. Ein fester Zufallsstartwert macht die 10.000 Durchläufe und damit den Vergleich reproduzierbar.

## Abgabe

- [Vergleich der Implementierungen](VERGLEICH.md)
- [Verwendete Prompts und Aufgabenkontext](PROMPTS.md)
