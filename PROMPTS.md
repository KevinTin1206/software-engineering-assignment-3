# Verwendete Prompts

## Originale Eingaben im Codex-Chat

Die erste Eingabe enthielt den Screenshot der Aufgabenstellung. Darin standen das Go-Backend für Texas Hold’em, die Varianten mit und ohne zweidimensionales Array samt Vergleich und die Funktion `calcWinProb(playerCards, talon, noOfPlayers)` mit einer Fließkommazahl von 0 bis 1.

> 这是软件工程的第3次作业 帮我分析一下看

Im selben Chat folgte der Auftrag zur Implementierung auf Grundlage des Screenshots.

> 我记得我github上有专门的仓库 放这门课的作业 你帮我检查一下看 如果有 就开始帮我做这个作业

## Entscheidungen bei der Umsetzung

Codex verwendete als Vergleichspunkt die Speicherung der Handkarten. Beide Varianten teilen sich die Simulation und die Handbewertung. Die Begriffe `talon` und `noOfPlayers` sowie die Behandlung eines Gleichstands wurden für diese Implementierung konkretisiert. Die [README](README.md) beschreibt diese Annahmen und die Benutzung.
