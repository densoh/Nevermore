package config

import "testing"

// The dice match the agreed table: fractions sum before truncating.
func TestSneakAttackDice(t *testing.T) {
	cases := []struct{ tier, rank, want int }{
		{9, 10, 0},   // below the tier gate
		{10, 0, 1},   // 1
		{10, 2, 2},   // 1 + 1
		{12, 1, 2},   // 0.67 + 1 + 0.5 = 2.17
		{13, 3, 3},   // 1 + 1 + 1.5 = 3.5
		{16, 5, 5},   // 2 + 1 + 2.5 = 5.5
		{20, 7, 7},   // 3.33 + 1 + 3.5 = 7.83
		{25, 10, 11}, // 5 + 1 + 5
	}
	for _, c := range cases {
		if got := SneakAttackDice(c.tier, c.rank); got != c.want {
			t.Errorf("tier %d rank %d: %d dice, want %d", c.tier, c.rank, got, c.want)
		}
	}
}

func TestSneakAttackChance(t *testing.T) {
	for attackers, want := range map[int]int{0: 100, 1: 75, 2: 50, 3: 25, 4: 0, 6: 0} {
		if got := SneakAttackChance(attackers); got != want {
			t.Errorf("%d other attackers: %d%%, want %d%%", attackers, got, want)
		}
	}
}

// Poison dice match the agreed table.
func TestPoisonStrikeDice(t *testing.T) {
	cases := []struct{ tier, rank, want int }{
		{10, 0, 2},
		{10, 3, 3},   // 2 + 1.5
		{13, 3, 4},   // 2 + 1.5 + 1.2 = 4.7
		{16, 5, 6},   // 2 + 2.5 + 2.4 = 6.9
		{20, 7, 9},   // 2 + 3.5 + 4 = 9.5
		{25, 10, 13}, // 2 + 5 + 6 = 13
	}
	for _, c := range cases {
		if got := PoisonStrikeDice(c.tier, c.rank); got != c.want {
			t.Errorf("tier %d rank %d: %d dice, want %d", c.tier, c.rank, got, c.want)
		}
	}
}

// Flat poison is 1 + (tier-10)/2, never below 1.
func TestPoisonStrikeFlat(t *testing.T) {
	for tier, want := range map[int]int{5: 1, 10: 1, 11: 1, 12: 2, 15: 3, 20: 6, 25: 8} {
		if got := PoisonStrikeFlat(tier); got != want {
			t.Errorf("tier %d: +%d, want +%d", tier, got, want)
		}
	}
}

func TestDeviousFromSpell(t *testing.T) {
	cases := map[string]string{
		"devious-apply-poison":    DeviousPoison,
		"devious-expose-weakness": DeviousExpose,
	}
	for spell, want := range cases {
		if got, ok := DeviousFromSpell(spell); !ok || got != want {
			t.Errorf("%q: %q %v, want %q", spell, got, ok, want)
		}
		if DeviousSpell(want) != spell {
			t.Errorf("DeviousSpell(%q) = %q, want %q", want, DeviousSpell(want), spell)
		}
	}
	for _, spell := range []string{"poison", "devious-poison", "devious-silence", "fireball", ""} {
		if _, ok := DeviousFromSpell(spell); ok {
			t.Errorf("%q read as a devious strike", spell)
		}
	}
}
