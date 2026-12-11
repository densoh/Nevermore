package objects

import (
	"reflect"
	"strings"
	"testing"

	"github.com/ArcCS/Nevermore/text"
)

func buffChar(effects map[string]string) *Character {
	c := &Character{Flags: map[string]bool{}, Modifiers: map[string]int{}, Effects: map[string]*Effect{}}
	for name, length := range effects {
		c.Effects[name] = NewEffect(length, 0, 0, func(int) {}, func() {})
	}
	return c
}

func TestExpiringBuffsWarnsOnceAndCombines(t *testing.T) {
	c := buffChar(map[string]string{
		"protection":  "45",
		"resist-fire": "30",
		"bless":       "600", // outside the window
		"poison":      "20",  // not a warned buff
	})
	want := []string{"protection", "resist fire"}
	if got := c.expiringBuffs(); !reflect.DeepEqual(got, want) {
		t.Fatalf("first check = %v, want %v", got, want)
	}
	if got := c.expiringBuffs(); len(got) != 0 {
		t.Fatalf("second check should not warn again, got %v", got)
	}
}

func TestExpiringBuffsRearmsAfterRecast(t *testing.T) {
	c := buffChar(map[string]string{"bless": "45"})
	if got := c.expiringBuffs(); len(got) != 1 {
		t.Fatalf("expected a warning, got %v", got)
	}
	c.Effects["bless"].Reset("900") // recast
	if got := c.expiringBuffs(); len(got) != 0 {
		t.Fatalf("fresh recast should not warn, got %v", got)
	}
	c.Effects["bless"].Reset("40") // back inside the window
	if got := c.expiringBuffs(); len(got) != 1 {
		t.Fatalf("expected the warning to re-arm, got %v", got)
	}
}

func TestEnvProtectedMsg(t *testing.T) {
	c := buffChar(map[string]string{"resist-fire": "400", "resist-air": "45"})
	fire := envProtectedMsg(c, "resist-fire", "Your fire resistance protects you from the environment")
	if !strings.HasPrefix(fire, text.Brown) || !strings.Contains(fire, "environment (about 7 minutes left).") {
		t.Errorf("fire line = %q", fire)
	}
	air := envProtectedMsg(c, "resist-air", "Your air resistance protects you from the icy winds")
	if !strings.HasPrefix(air, text.Red) || !strings.Contains(air, "winds (45 seconds left).") {
		t.Errorf("air line = %q", air)
	}
}
