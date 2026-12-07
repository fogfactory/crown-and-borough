package models

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
)

// TestFrontCrossesTheSameBordersAsTheEngine keeps the reach table of the front
// (web/src/lib/borders.ts) in step with the one the engine uses.
func TestFrontCrossesTheSameBordersAsTheEngine(t *testing.T) {
	source, err := os.ReadFile("../../web/src/lib/borders.ts")
	if err != nil {
		t.Fatal(err)
	}
	for _, reach := range []BorderReach{ReachAttack, ReachSupport, ReachManeuver} {
		pattern := regexp.MustCompile(fmt.Sprintf(`(?m)^\s*%s: \[([^\]]*)\]`, reach))
		match := pattern.FindSubmatch(source)
		if match == nil {
			t.Fatalf("no %q entry in borders.ts", reach)
		}
		var front []BorderKind
		for _, kind := range strings.Split(string(match[1]), ",") {
			if kind = strings.Trim(strings.TrimSpace(kind), "'"); kind != "" {
				front = append(front, BorderKind(kind))
			}
		}
		if fmt.Sprint(front) != fmt.Sprint(CrossableKinds(reach)) {
			t.Errorf("%s: front crosses %v, engine crosses %v", reach, front, CrossableKinds(reach))
		}
	}
}
