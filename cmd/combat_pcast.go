package cmd

import (
	"math"
	"strconv"

	"github.com/ArcCS/Nevermore/config"
	"github.com/ArcCS/Nevermore/objects"
	"github.com/ArcCS/Nevermore/permissions"
	"github.com/ArcCS/Nevermore/text"
	"github.com/ArcCS/Nevermore/utils"
)

func init() {
	addHandler(pcast{},
		"Usage:  pcast spell_name \n\n Casts a buff spell on yourself and every party member in the room at once. "+
			"Requires level "+strconv.Itoa(config.PartyCastMinTier)+" and enough mana to cast the spell once for each person it lands on.",
		permissions.Mage|permissions.Bard|permissions.Cleric|permissions.Ranger|permissions.Paladin|permissions.Thief|permissions.Monk|permissions.Gamemaster|permissions.Dungeonmaster|permissions.Builder|permissions.Barbarian|permissions.Fighter,
		"pcast", "partycast")
}

type pcast cmd

// partyInRoom returns the caster plus every member of the caster's party
// standing in the same room. Staff riding along in a party are skipped.
func partyInRoom(s *state) []*objects.Character {
	leader := s.actor.PartyFollow
	if leader == "" {
		if len(s.actor.PartyFollowers) == 0 {
			return []*objects.Character{s.actor}
		}
		leader = s.actor.Name
	}
	members := []*objects.Character{s.actor}
	for _, c := range s.where.Chars.Contents {
		if c == s.actor || (c.Name != leader && c.PartyFollow != leader) {
			continue
		}
		if c.Permission.HasAnyFlags(permissions.Builder, permissions.Dungeonmaster, permissions.Gamemaster) {
			continue
		}
		members = append(members, c)
	}
	return members
}

func (pcast) process(s *state) {
	if len(s.words) < 1 {
		s.msg.Actor.SendInfo("What do you want to cast on your party?")
		return
	}
	staff := s.actor.Permission.HasAnyFlags(permissions.Builder, permissions.Dungeonmaster, permissions.Gamemaster)

	if !staff && s.actor.Tier < config.PartyCastMinTier {
		s.msg.Actor.SendBad("You must be level " + strconv.Itoa(config.PartyCastMinTier) + " to cast on your whole party.")
		return
	}
	if !s.requireStamina() {
		return
	}
	if s.actor.CheckFlag("singing") && s.actor.Class != config.BARD {
		s.msg.Actor.SendBad("You can't cast a spell while singing!")
		return
	}

	spellInstance, ok := objects.ResolveSpell(s.input[0])
	if !ok {
		s.msg.Actor.SendBad("What spell do you want to cast?")
		return
	}
	if !config.PartyCastable(spellInstance.Name) {
		s.msg.Actor.SendBad("You can't cast " + spellInstance.Name + " on your whole party.")
		return
	}
	if !utils.StringIn(spellInstance.Name, s.actor.Spells) && s.actor.Class != 100 {
		s.msg.Actor.SendBad("You do not have that spell in your spellbook.")
		return
	}
	if !staff {
		if minLevel, ok := spellInstance.Classes[config.AvailableClasses[s.actor.Class]]; !ok {
			s.msg.Actor.SendBad("The comprehension of this spell is beyond you.")
			return
		} else if s.actor.Tier < minLevel {
			s.msg.Actor.SendBad("You are not high enough level to cast this spell.")
			return
		}
	}
	if ready, msg := s.actor.TimerReady("cast"); !ready {
		s.msg.Actor.SendBad(msg)
		return
	}

	members := partyInRoom(s)
	if len(members) < 2 {
		s.msg.Actor.SendBad("None of your party is here.")
		return
	}

	cost := spellInstance.Cost
	if s.actor.Class == config.MONK {
		cost = max(1, cost/config.MonkSpellCostDivisor)
	}
	total := cost * len(members)
	if s.actor.Mana.Current < total && s.actor.Class != 100 {
		s.msg.Actor.SendBad("You need " + strconv.Itoa(total) + " mana to cast " + spellInstance.Name + " on your party of " + strconv.Itoa(len(members)) + ".")
		return
	}
	if objects.Rooms[s.actor.ParentId].Flags["no_magic"] {
		s.msg.Actor.SendBad("An oppressive anti-magic aura prevents you from casting magic here.")
		return
	}

	// Same fizzle rule as cast. A fizzle costs one casting, not the whole party's.
	castStat := s.actor.GetStat("int")
	if castStat < config.IntMajorPenalty {
		fizzlePenalty := int(math.Min(float64(config.FizzleSave*(config.IntMajorPenalty-castStat)), 75))
		if utils.Roll(100, 1, 0) <= fizzlePenalty {
			s.msg.Actor.SendBad("You attempt to cast the spell, but it fizzles out.")
			s.actor.Mana.Current -= cost
			s.actor.SetTimer("cast", 8)
			return
		}
	}

	s.actor.RunHook("combat")
	noteSingingCast(s)
	s.msg.Actor.SendGood("You chant: \"" + spellInstance.Chant + "\"")
	s.msg.Observers.SendGood(s.actor.Name + " chants: \"" + spellInstance.Chant + "\"")
	s.actor.FlagOn("casting", "cast")
	for _, member := range members {
		msg := objects.Cast(s.actor, member, spellInstance.Effect, spellInstance.Magnitude)
		if member == s.actor {
			if msg != "" {
				s.msg.Actor.SendGood(msg)
			}
			continue
		}
		out := text.Info + s.actor.Name + " cast a " + spellInstance.Name + " spell on you\n"
		if msg != "" {
			out += text.Good + msg + "\n"
		}
		_, _ = member.Write([]byte(out))
	}
	s.actor.FlagOff("casting", "cast")
	s.actor.Mana.Subtract(total)
	s.actor.SetTimer("cast", config.CombatCooldown)
	s.msg.Actor.SendGood("You cast a " + spellInstance.Name + " spell on your party (" + strconv.Itoa(len(members)) + " people, " + strconv.Itoa(total) + " mana).")
	s.msg.Observers.SendGood(s.actor.Name + " cast a " + spellInstance.Name + " spell on " + config.PosPronoun(s.actor.Gender) + " party.")
	s.ok = true
}
