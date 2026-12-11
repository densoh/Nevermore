package cmd

import (
	"testing"

	"github.com/ArcCS/Nevermore/config"
	"github.com/ArcCS/Nevermore/message"
	"github.com/ArcCS/Nevermore/objects"
)

func TestMatchDevious(t *testing.T) {
	cases := map[string]string{
		"apply-poison":    config.DeviousPoison,
		"app-p":           config.DeviousPoison,
		"apply":           config.DeviousPoison,
		"a":               config.DeviousPoison,
		"poison":          config.DeviousPoison,
		"poi":             config.DeviousPoison,
		"expose":          config.DeviousExpose,
		"expose-weakness": config.DeviousExpose,
		"weak":            config.DeviousExpose,
		"e":               config.DeviousExpose,
		"poison-apply":    "", // out of order
		"apply-weakness":  "",
		"exp-weak":        config.DeviousExpose,
		"silence":         "",
		"":                "",
		"-":               "",
	}
	for word, want := range cases {
		if got := matchDevious(word); got != want {
			t.Errorf("%q matched %q, want %q", word, got, want)
		}
	}
}

// Expose weakness lands once; a second one on the same mob does nothing.
func TestFireDeviousExpose(t *testing.T) {
	s := attackerState(config.THIEF, &objects.Item{ItemType: 0})
	s.msg.Actor = &message.Buffer{}
	mob := sneakMob("Tank")
	mob.Flags = map[string]bool{}
	mob.Armor = 50

	fireDevious(s, mob, config.DeviousExpose)
	if got := mob.EffectiveArmor(); got != 50-config.ExposeWeaknessArmor {
		t.Errorf("armor %d, want %d", got, 50-config.ExposeWeaknessArmor)
	}
	fireDevious(s, mob, config.DeviousExpose)
	if got := mob.EffectiveArmor(); got != 50-config.ExposeWeaknessArmor {
		t.Errorf("expose stacked: armor %d", got)
	}
}

// A mob the hit killed takes no strike.
func TestFireDeviousSkipsDeadMob(t *testing.T) {
	s := attackerState(config.THIEF, &objects.Item{ItemType: 0})
	s.msg.Actor = &message.Buffer{}
	mob := sneakMob("Tank")
	mob.Flags = map[string]bool{}
	mob.Armor = 50
	mob.Stam.Current = 0
	fireDevious(s, mob, config.DeviousExpose)
	if mob.CheckFlag("exposed") {
		t.Error("strike landed on a dead mob")
	}
}

// Strikes must be learned from a scroll before they can be used.
func TestKnowsDevious(t *testing.T) {
	s := attackerState(config.THIEF, &objects.Item{ItemType: 0})
	if knowsDevious(s, config.DeviousPoison) {
		t.Fatal("unlearned strike reported known")
	}
	s.actor.Spells = []string{"light", config.DeviousSpell(config.DeviousPoison)}
	if !knowsDevious(s, config.DeviousPoison) || knowsDevious(s, config.DeviousExpose) {
		t.Error("known strikes not read from the spell list")
	}
}
