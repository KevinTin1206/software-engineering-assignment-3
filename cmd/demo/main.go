package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	holdem "github.com/KevinTin1206/software-engineering-assignment-3"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	flags := flag.NewFlagSet("demo", flag.ContinueOnError)
	flags.SetOutput(out)
	hand := flags.String("hand", "AH AD", "Zwei Handkarten, z. B. \"AH AD\"")
	board := flags.String("board", "2C 7D 9S", "Bekannte Gemeinschaftskarten, leer für Preflop")
	players := flags.Int("players", 3, "Anzahl aller Spieler einschließlich des eigenen Spielers")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unerwartetes Argument: %s", flags.Arg(0))
	}

	codes := strings.Fields(strings.ToUpper(*hand))
	if len(codes) != 2 {
		return fmt.Errorf("-hand erwartet genau zwei Karten")
	}
	playerCards := [2]holdem.Card{holdem.Card(codes[0]), holdem.Card(codes[1])}
	var talon holdem.Talon
	for _, code := range strings.Fields(strings.ToUpper(*board)) {
		talon.Board = append(talon.Board, holdem.Card(code))
	}

	flat, err := holdem.CalcWinProb(playerCards, talon, *players)
	if err != nil {
		return err
	}
	matrix, err := holdem.CalcWinProb2D(playerCards, talon, *players)
	if err != nil {
		return err
	}

	fmt.Fprintf(out, "Hand %v | Board %v | Spieler %d\n", playerCards, talon.Board, *players)
	fmt.Fprintf(out, "Eindimensional: %.4f (%.2f%%)\n", flat, 100*flat)
	fmt.Fprintf(out, "Zweidimensional: %.4f (%.2f%%)\n", matrix, 100*matrix)
	return nil
}
