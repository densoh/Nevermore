package cmd

import (
	"strings"
	"testing"

	"github.com/ArcCS/Nevermore/objects"
)

// partyMember builds a character following leader, standing in room.
func partyMember(name, leader string, parentID int) *objects.Character {
	return &objects.Character{
		Object:        objects.Object{Name: name},
		PartyFollow:   leader,
		ParentId:      parentID,
		Flags:         map[string]bool{},
		Modifiers:     map[string]int{},
		FlagProviders: map[string][]string{},
		Effects:       map[string]*objects.Effect{},
	}
}

// pcastState is a tier 20 mage leading a party with two members in the room.
func pcastState(input ...string) (*state, []*objects.Character) {
	s := casterState(input...)
	s.actor.Spells = append(s.actor.Spells, "protection")
	a := partyMember("Alpha", "Caster", -1)
	b := partyMember("Bravo", "Caster", -1)
	s.actor.PartyFollowers = []string{"Alpha", "Bravo"}
	s.where.Chars.Contents = append(s.where.Chars.Contents, a, b)
	return s, []*objects.Character{a, b}
}

func TestPcastBuffsWholePartyAndChargesPerMember(t *testing.T) {
	s, members := pcastState("protection")

	pcast{}.process(s)

	if !s.ok {
		t.Fatalf("pcast failed: %q", actorText(s))
	}
	if s.actor.Mana.Current != 100-3*10 {
		t.Errorf("mana = %d, want %d (10 x 3 people)", s.actor.Mana.Current, 100-30)
	}
	for _, c := range append(members, s.actor) {
		if !c.HasEffect("protection") {
			t.Errorf("%s did not get protection", c.Name)
		}
	}
}

func TestPcastFollowerCastsOnLeaderAndOtherFollowers(t *testing.T) {
	s, _ := pcastState("protection")
	// Make the caster a follower of Alpha instead of the leader.
	leader := s.where.Chars.Contents[1]
	leader.PartyFollow = ""
	s.actor.PartyFollowers = nil
	s.actor.PartyFollow = "Alpha"
	s.where.Chars.Contents[2].PartyFollow = "Alpha"

	pcast{}.process(s)

	if !s.ok || s.actor.Mana.Current != 70 {
		t.Fatalf("ok=%v mana=%d: %q", s.ok, s.actor.Mana.Current, actorText(s))
	}
}

func TestPcastSkipsMembersInOtherRooms(t *testing.T) {
	s, members := pcastState("protection")
	s.where.Chars.Contents = s.where.Chars.Contents[:2] // Bravo wandered off

	pcast{}.process(s)

	if s.actor.Mana.Current != 80 {
		t.Errorf("mana = %d, want 80 (2 people)", s.actor.Mana.Current)
	}
	if members[1].HasEffect("protection") {
		t.Error("absent member was buffed")
	}
}

func TestPcastRefusals(t *testing.T) {
	cases := []struct {
		name  string
		setup func(s *state)
		spell string
		want  string
	}{
		{"low tier", func(s *state) { s.actor.Tier = 14 }, "protection", "level 15"},
		{"not enough mana", func(s *state) { s.actor.Mana.Current = 29 }, "protection", "need 30 mana"},
		{"not a buff", func(s *state) {}, "vigor", "can't cast vigor on your whole party"},
		{"self only", func(s *state) { s.actor.Spells = append(s.actor.Spells, "inertial-barrier") }, "inertial-barrier", "whole party"},
		{"no party here", func(s *state) { s.where.Chars.Contents = s.where.Chars.Contents[:1] }, "protection", "None of your party"},
	}
	for _, tc := range cases {
		s, _ := pcastState(tc.spell)
		tc.setup(s)
		mana := s.actor.Mana.Current

		pcast{}.process(s)

		if s.ok {
			t.Errorf("%s: pcast succeeded", tc.name)
		}
		if s.actor.Mana.Current != mana {
			t.Errorf("%s: mana spent on a refused cast", tc.name)
		}
		if got := actorText(s); !strings.Contains(got, tc.want) {
			t.Errorf("%s: message %q does not contain %q", tc.name, got, tc.want)
		}
	}
}
