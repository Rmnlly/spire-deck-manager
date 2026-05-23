package codex

import "strings"

// ActCount is the number of acts in a full run.
const ActCount = 4

// ActNames lists the act themes in run order (index 0 == act 1).
var ActNames = []string{"Overgrowth", "Hive", "Glory", "Underdocks"}

// EncounterActLabel maps a 1-based act ordinal to the act label string used in
// encounters.json and events.json. The first three acts are numbered in the
// data; Underdocks (act 4) is not, so it's matched by bare name.
func EncounterActLabel(act int) string {
	switch act {
	case 1:
		return "Act 1 - Overgrowth"
	case 2:
		return "Act 2 - Hive"
	case 3:
		return "Act 3 - Glory"
	case 4:
		return "Underdocks"
	}
	return ""
}

// ActName returns the theme name for a 1-based act ordinal, or "" if out of range.
func ActName(act int) string {
	if act >= 1 && act <= len(ActNames) {
		return ActNames[act-1]
	}
	return ""
}

// EncountersForAct returns the combat encounters belonging to the given act.
func (c *Codex) EncountersForAct(act int) []*Encounter {
	label := EncounterActLabel(act)
	if label == "" {
		return nil
	}
	out := make([]*Encounter, 0, 24)
	for i := range c.Encounters {
		if c.Encounters[i].Act == label {
			out = append(out, &c.Encounters[i])
		}
	}
	return out
}

// EventsForAct returns events for the given act plus act-agnostic events
// (those with no act tag), which can appear in any act.
func (c *Codex) EventsForAct(act int) []*Event {
	label := EncounterActLabel(act)
	out := make([]*Event, 0, 24)
	for i := range c.Events {
		a := strings.TrimSpace(c.Events[i].Act)
		if a == label || a == "" {
			out = append(out, &c.Events[i])
		}
	}
	return out
}
