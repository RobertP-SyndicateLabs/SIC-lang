package compiler

import (
	"fmt"
	"strings"
	"testing"
)

// Contextual renewal must never consume a following ordinary mutation.
// This matrix is also runnable on the pre-renewal maintained runtime.
func TestRenewalContextualMutationCompatibility(t *testing.T) {
	for _, name := range []string{"renewing", "Renewing", "RENEWING", "rEnEwInG"} {
		for _, becomes := range []string{"BECOMES", "becomes", "BeCoMeS"} {
			for _, args := range []bool{false, true} {
				for _, gap := range []string{"\n", "\n\n", "\n \n"} {
					for _, loop := range []bool{false, true} {
						label := fmt.Sprintf("%s/%s/args=%t/gap=%q/loop=%t", name, becomes, args, gap, loop)
						t.Run(label, func(t *testing.T) {
							work := "WORK P:\n SAY: 7\nCEASE WORK.\n"
							call := " SUMMON WORK P"
							if args {
								work = "WORK P WITH SIGIL value AS INTEGER:\n SAY: value\nCEASE WORK.\n"
								call += " WITH SIGIL " + name
							}
							body := call + gap + " " + name + " " + becomes + " 8\n"
							if loop {
								body = " REPEAT WHILE " + name + " IS LESS THAN 8:\n" + body + " CEASE REPEAT\n"
							}
							src := canonicalTestHeader + work + "WORK MAIN:\n SIGIL " + name + " BE 7\n" + body + " SAY: " + name + "\nCEASE WORK.\n"
							var out strings.Builder
							if err := ExecuteCanonical(src, "contextual.sic", &out); err != nil || out.String() != "7\n8\n" {
								t.Fatalf("ordinary call/mutation: %v, output=%q", err, out.String())
							}
						})
					}
				}
			}
		}
	}
}
