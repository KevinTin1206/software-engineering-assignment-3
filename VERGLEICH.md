# Vergleich der beiden Varianten

Beide Go-Varianten berechnen für dieselben Handkarten, denselben Talon und dieselbe Spielerzahl die Gewinnwahrscheinlichkeit. Die Unterschiede liegen in der Ablage und im Zugriff auf die zwei Handkarten pro Spieler.

| Merkmal | Eindimensional | Zweidimensional |
| --- | --- | --- |
| Typ | `[maxPlayers * cardsPerPlayer]cardID` | `[maxPlayers][cardsPerPlayer]cardID` |
| Aufbau | Die Karten jedes Spielers bilden einen zusammenhängenden Abschnitt im Array. | Jeder Spieler hat eine Zeile mit zwei Karten. |
| Erste Karte von Spieler mit Index 2 | Index `2 * cardsPerPlayer`, also `4` | Zugriff `hands[2][0]` |
| Eine Hand lesen oder schreiben | Startposition berechnen und auf zwei aufeinanderfolgende Elemente zugreifen. | Die Zeile direkt über den Spielerindex lesen oder schreiben. |
| Kapazität | 20 Kartenwerte für höchstens zehn Spieler | 10 Zeilen mit jeweils 2 Kartenwerten |

Die zweidimensionale Form bildet den Zusammenhang zwischen Spieler und Karte direkt im Typ ab. Für diese Aufgabe ist der Zugriff damit einfacher zu erklären. Die eindimensionale Form speichert alle Handkarten in einer Folge. Beim Zugriff muss der Code den richtigen Anfang des jeweiligen Abschnitts berechnen.

Beide Arrays speichern gleich viele Kartenwerte. Beide Varianten verwenden dieselbe Logik für Ziehung, Handbewertung und Vergleich. Der feste Zufallsstartwert erzeugt bei denselben Eingaben dieselben Ziehungen. So lässt sich überprüfen, ob die Ergebnisse trotz der unterschiedlichen Speicherung übereinstimmen.

## Überprüfung

Mit `go run ./cmd/demo` liefern beide Varianten für `AH AD` auf dem Board `2C 7D 9S` mit drei Spielern den Schätzwert `0.7313` (73,13 %).

`go test ./...` prüft unter anderem einen sicheren Sieg, eine sichere Niederlage, einen Gleichstand und einen kleinen Vorrat mit drei möglichen gegnerischen Händen. In diesem letzten Fall gewinnt die eigene Hand gegen zwei der drei möglichen Hände, sodass die Simulation in der Nähe von `2/3` liegen muss.
