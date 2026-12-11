package cmd

import (
	"strings"

	"github.com/ArcCS/Nevermore/config"
	"github.com/ArcCS/Nevermore/permissions"
	"github.com/ArcCS/Nevermore/utils"
)

func init() {
	addHandler(devious{},
		"Usage:  devious <strike> [target] [#]\n\n"+
			"Attack with a devious strike. If the hit lands as a sneak attack, the\n"+
			"strike goes in its place; otherwise it is an ordinary hit, so it works\n"+
			"as your regular attack. With no target it attacks whatever you are\n"+
			"fighting.\n\n"+
			"  devious                     show the strikes you know\n"+
			"  devious <strike> [target]   attack with a strike\n\n"+
			"Devious strikes are learned from scrolls.\n\n"+
			"Strikes:\n"+
			"  apply-poison     poison seeps into the wound and keeps hurting it\n"+
			"  expose-weakness  open a hole in the enemy's armor for everyone to\n"+
			"                   strike at, until it dies; it doesn't stack\n\n"+
			"Type help <strike> for more on each one.",
		permissions.Thief,
		"devious")
}

type devious cmd

func (devious) process(s *state) {
	if !s.requireTier(config.SneakAttackTier) {
		return
	}

	if len(s.words) < 1 {
		lines := []string{"Devious strikes you know:"}
		known := 0
		for _, name := range config.DeviousStrikeOrder {
			if knowsDevious(s, name) {
				lines = append(lines, "  "+name)
				known++
			}
		}
		if known == 0 {
			lines = append(lines, "  none yet; they are learned from scrolls")
		}
		s.msg.Actor.SendInfo(strings.Join(lines, "\n"))
		return
	}

	word := strings.ToLower(s.words[0])
	strike := matchDevious(word)
	if strike == "" {
		s.msg.Actor.SendBad("You don't know a devious strike called " + word + ".")
		return
	}
	if !knowsDevious(s, strike) {
		s.msg.Actor.SendBad("You haven't learned " + strike + ". Devious strikes are learned from scrolls.")
		return
	}
	if !s.requireTier(config.DeviousStrikeTiers[strike]) {
		return
	}
	if len(s.input) < 2 && s.actor.Victim == nil {
		s.msg.Actor.SendBad("Attack what exactly?")
		return
	}

	// The strike is an attack: it runs on the same checks and timer as kill.
	if !s.requireSight() || !s.requireStamina() {
		return
	}
	if ready, msg := s.actor.TimerReady("combat"); !ready {
		s.msg.Actor.SendBad(msg)
		return
	}

	attackTarget(s, s.input[1:], strike)
}

// matchDevious finds the strike a word names. Its hyphenated parts may each be
// cut short, as long as they run in order through the strike's name from any
// of its parts: "apply-poison", "app-poi", "apply", "poison" and "poi" all
// name apply-poison. A match shared by two
// strikes names neither.
func matchDevious(word string) string {
	typed := deviousWords(word)
	if len(typed) == 0 {
		return ""
	}
	found := ""
	for _, name := range config.DeviousStrikeOrder {
		if deviousNameMatches(deviousWords(name), typed) {
			if found != "" {
				return ""
			}
			found = name
		}
	}
	return found
}

// deviousWords splits a strike name or typed word into its lowercase
// hyphenated parts.
func deviousWords(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return r == '-'
	})
}

// deviousNameMatches reports whether typed prefixes a run of name's parts,
// in order, starting at any part.
func deviousNameMatches(name, typed []string) bool {
	for start := 0; start+len(typed) <= len(name); start++ {
		matched := true
		for i, t := range typed {
			if !strings.HasPrefix(name[start+i], t) {
				matched = false
				break
			}
		}
		if matched {
			return true
		}
	}
	return false
}

// knowsDevious reports whether the actor has learned the strike from a scroll.
func knowsDevious(s *state, strike string) bool {
	return utils.StringIn(config.DeviousSpell(strike), s.actor.Spells)
}
