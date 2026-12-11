package config

import (
	"math"
	"strconv"
	"strings"
)

// BuffExpiryWarningSeconds is how long before a timed spell buff runs out
// that its owner gets a one-time "will fade soon" warning (2026-12-10). The
// check runs on the 8s character tick, so the warning lands 53-60s out.
const BuffExpiryWarningSeconds = 60

// BuffTimeLeftMinutesAbove is the remaining time, in seconds, above which
// buff time is shown in rounded minutes instead of seconds.
const BuffTimeLeftMinutesAbove = 120

// ExpiryWarnedBuffs are the timed spell buffs that warn before they fade.
// Songs, stances, seals, berserk and harmful effects have their own messaging
// and are left out on purpose.
var ExpiryWarnedBuffs = map[string]bool{
	"light":            true,
	"bless":            true,
	"protection":       true,
	"invisibility":     true,
	"detect-invisible": true,
	"levitate":         true,
	"resist-fire":      true,
	"resist-magic":     true,
	"resist-air":       true,
	"resist-water":     true,
	"resist-earth":     true,
	"resist-poison":    true,
	"resist-disease":   true,
	"resist-acid":      true,
	"resilient-aura":   true,
	"reflection":       true,
	"dodge":            true,
	"inertial-barrier": true,
	"surge":            true,
}

// BuffDisplayName turns an effect key like "resist-fire" into "resist fire".
func BuffDisplayName(effectName string) string {
	return strings.ReplaceAll(effectName, "-", " ")
}

// FormatBuffTimeLeft describes remaining buff time: "about N minutes left"
// above BuffTimeLeftMinutesAbove seconds, "N seconds left" at or below it.
func FormatBuffTimeLeft(seconds float64) string {
	if seconds > BuffTimeLeftMinutesAbove {
		return "about " + strconv.Itoa(int(math.Round(seconds/60))) + " minutes left"
	}
	s := max(0, int(math.Ceil(seconds)))
	if s == 1 {
		return "1 second left"
	}
	return strconv.Itoa(s) + " seconds left"
}

// JoinWords joins words as "a", "a and b", or "a, b and c".
func JoinWords(words []string) string {
	switch len(words) {
	case 0:
		return ""
	case 1:
		return words[0]
	}
	return strings.Join(words[:len(words)-1], ", ") + " and " + words[len(words)-1]
}

// PartyCastMinTier is the tier a caster needs to use pcast (2026-12-10).
const PartyCastMinTier = 15

// PartyCastable reports whether a spell can be party cast: the timed spell
// buffs, except inertial barrier, which only works on the caster.
func PartyCastable(spellName string) bool {
	return ExpiryWarnedBuffs[spellName] && spellName != "inertial-barrier"
}
