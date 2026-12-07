package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestDemoDisplaysBothProbabilities(t *testing.T) {
	var out bytes.Buffer
	err := run([]string{"-hand", "AS KS", "-board", "QS JS TS", "-players", "3"}, &out)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{"Eindimensional: 1.0000 (100.00%)", "Zweidimensional: 1.0000 (100.00%)"} {
		if !strings.Contains(out.String(), line) {
			t.Errorf("missing %q in %q", line, out.String())
		}
	}
}

func TestDemoRejectsIncorrectHandSize(t *testing.T) {
	if err := run([]string{"-hand", "AS"}, &bytes.Buffer{}); err == nil {
		t.Fatal("expected an error for a hand with a single card")
	}
}
