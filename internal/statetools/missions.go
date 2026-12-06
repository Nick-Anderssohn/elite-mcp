package statetools

import (
	"context"
	"strconv"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// missionsName is the tool's name.
const missionsName = "missions"

// missionsDescription is what the model reads to decide when and how to call
// the tool. What the tool does comes first. It says where a mission's details
// come from and when they are missing, what each status means, that expired
// is the server reading the clock, that passengers are not described, the
// limit of rows, and ends with one example call.
var missionsDescription = "Lists the missions the player has taken in Elite Dangerous and not yet handed in: " +
	"for each, its name, its status, the faction that gave it, where it was taken, where it sends the player, when it expires, " +
	"its reward in credits, and what it asks for, such as the commodity and count to deliver and how many are delivered, or the kills and their target. " +
	"It reads the game's own journal files on this PC, and changes nothing; it calls no outside service. " +
	"The list is the game's own list of missions from the last login, with every mission line since applied: missions taken, handed in, failed, abandoned and redirected. " +
	"A mission's details come from the line the game wrote when it was accepted, " +
	"so a mission accepted longer ago than the journal files reach is listed with its name, status and expiry alone, with details_known false and details_missing_because saying why; " +
	"so may a mission the game listed as failed, whose acceptance is not searched for in older files. " +
	"status is one of: active, still to be done; " +
	"ready_to_hand_in, done, because the mission now sends the player back to where it was taken, or the game listed it as complete; " +
	"failed, as the game listed it at login; " +
	"expired, past its expires_at by the server's reading of the clock, which the game may not have said yet, because it fails a mission at its expiry before its journal says so. " +
	"name is the title the game gives the mission, in the game's language, or its code when there is none. " +
	"Passengers are not described. " +
	"At most " + strconv.Itoa(commander.MaxMissionRows) + " missions are listed, the earliest expiry first and those with no expiry last; total counts them all and left_out those not listed. " +
	"Every answer says how old it is, in as_of and age_seconds, and lists in not_known each part it could not find, with why, instead of guessing.\n" +
	`Example: {}`

// missionsInput is the tool's arguments: none.
type missionsInput struct{}

// missionsOutput is the tool's answer. A part that is not known is left out
// and listed in not_known.
type missionsOutput struct {
	ListAsOf string          `json:"list_as_of,omitempty" jsonschema:"When the game last wrote the list of missions, at a login, in UTC, RFC 3339."`
	Missions []missionOutput `json:"missions" jsonschema:"One row for each mission, the earliest expiry first and those with no expiry last. Empty when the player has none, or when the missions are not known."`
	Total    *int            `json:"total,omitempty" jsonschema:"How many missions the player has, those left out included. Absent when the missions are not known."`
	LeftOut  *int            `json:"left_out,omitempty" jsonschema:"How many missions are not listed, past the most one answer lists. Present only then."`
	envelope
}

// missionOutput is one mission. A mission whose details are not known has
// name, status, expires_at, details_known and details_missing_because alone.
type missionOutput struct {
	Name                  string `json:"name,omitempty" jsonschema:"The title the game gives the mission, in the game's language; the mission's code when there is none."`
	Status                string `json:"status" jsonschema:"active, ready_to_hand_in, failed or expired."`
	Faction               string `json:"faction,omitempty" jsonschema:"The faction that gave the mission."`
	AcceptedAt            string `json:"accepted_at,omitempty" jsonschema:"When the player took the mission, in UTC, RFC 3339."`
	ExpiresAt             string `json:"expires_at,omitempty" jsonschema:"When the mission expires, in UTC, RFC 3339. Absent when the game gave no expiry."`
	OriginSystem          string `json:"origin_system,omitempty" jsonschema:"The system the player was in when they took the mission."`
	OriginStation         string `json:"origin_station,omitempty" jsonschema:"The station the player was at when they took the mission."`
	DestinationSystem     string `json:"destination_system,omitempty" jsonschema:"The system the mission sends the player to."`
	DestinationStation    string `json:"destination_station,omitempty" jsonschema:"The station the mission sends the player to."`
	DestinationSettlement string `json:"destination_settlement,omitempty" jsonschema:"The settlement the mission sends the player to."`
	RewardCr              *int64 `json:"reward_cr,omitempty" jsonschema:"The reward in credits, as the game gave it when the mission was taken."`
	Commodity             string `json:"commodity,omitempty" jsonschema:"The commodity the mission asks for, by the name the game gave it, in the game's language, or its code."`
	Count                 *int   `json:"count,omitempty" jsonschema:"How many units of the commodity the mission asks for."`
	Collected             *int   `json:"collected,omitempty" jsonschema:"How many units of the mission's cargo have been collected, as the game last wrote it."`
	Delivered             *int   `json:"delivered,omitempty" jsonschema:"How many units of the mission's cargo have been delivered, as the game last wrote it."`
	KillCount             *int   `json:"kill_count,omitempty" jsonschema:"How many kills the mission asks for."`
	TargetType            string `json:"target_type,omitempty" jsonschema:"The kind of target the mission asks for, by the name the game gave it, in the game's language, or its code."`
	TargetFaction         string `json:"target_faction,omitempty" jsonschema:"The faction of the mission's targets."`
	Wing                  *bool  `json:"wing,omitempty" jsonschema:"Whether it is a wing mission."`
	DetailsKnown          bool   `json:"details_known" jsonschema:"Whether the line the game wrote when the mission was accepted was read. When false the row has name, status and expires_at alone."`
	DetailsMissingBecause string `json:"details_missing_because,omitempty" jsonschema:"Why the mission's details are not known. Present only then."`
}

// missionsPart is the missions when they are not known.
var missionsPart = part{
	name:     "missions",
	how:      "The game writes the list of missions at each login.",
	arriving: "The game writes it as the login loads; ask again in a moment.",
}

// missionDetailsPart words why a mission's details are not known. Only its
// why reaches the model, in the row's details_missing_because.
var missionDetailsPart = part{
	name:         "missions[].details",
	notLookedFor: "The game listed the mission as failed, and older journal files are not searched for a failed mission's acceptance.",
}

// missionsDef returns the tool's Def. It takes no argument. The tool reads
// files on this PC only, so it is not open-world.
func missionsDef() toolkit.Def {
	return toolkit.Def{
		Name:        missionsName,
		Description: missionsDescription,
		OpenWorld:   false,
	}
}

func addMissions(s *mcp.Server, t Tracker, e errorTexts) error {
	return toolkit.Add(s, missionsDef(), func(ctx context.Context, _ missionsInput) (missionsOutput, error) {
		v, err := ask(ctx, e, t.Missions, func(v commander.MissionsView) commander.Meta { return v.Meta })
		if err != nil {
			return missionsOutput{}, err
		}
		return missionsOut(v), nil
	})
}

// missionsOut maps a view to the answer, field by field. Only the fields
// named here reach the model. The order, the status and the count are
// commander's.
func missionsOut(v commander.MissionsView) missionsOutput {
	out := missionsOutput{Missions: []missionOutput{}}
	m := v.Missions
	if m.Known != commander.KnownYes {
		out.envelope = newEnvelope(v.Meta, []notKnown{missionsPart.missing(m.Known)})
		return out
	}
	out.ListAsOf = timestamp(m.ListedAt)
	for _, r := range m.Rows {
		out.Missions = append(out.Missions, missionOut(r))
	}
	out.Total = ptr(m.Total)
	if m.LeftOut > 0 {
		out.LeftOut = ptr(m.LeftOut)
	}
	out.envelope = newEnvelope(v.Meta, nil)
	return out
}

// missionOut maps one mission to its row. A mission whose details are not
// known has its name, status and expiry alone, and why.
func missionOut(r commander.Mission) missionOutput {
	row := missionOutput{
		Name:   nameOrCode(r.Title, r.Name.Value),
		Status: string(r.Status),
	}
	if r.Expires.Given {
		row.ExpiresAt = timestamp(r.Expires.Value)
	}
	if r.Details != commander.KnownYes {
		row.DetailsMissingBecause = missionDetailsPart.missing(r.Details).Why
		return row
	}
	row.DetailsKnown = true
	if r.AcceptedAt.Given {
		row.AcceptedAt = timestamp(r.AcceptedAt.Value)
	}
	row.Faction = r.Faction.Value
	row.OriginSystem, row.OriginStation = r.OriginSystem.Value, r.OriginStation.Value
	row.DestinationSystem, row.DestinationStation = r.DestinationSystem.Value, r.DestinationStation.Value
	row.DestinationSettlement = r.DestinationSettlement.Value
	row.RewardCr = optPtr(r.Reward)
	row.Commodity = nameOrCode(r.CommodityName, r.Commodity.Value)
	row.Count = optPtr(r.Count)
	row.Collected, row.Delivered = optPtr(r.Collected), optPtr(r.Delivered)
	row.KillCount = optPtr(r.KillCount)
	row.TargetType = nameOrCode(r.TargetTypeName, r.TargetType.Value)
	row.TargetFaction = r.TargetFaction.Value
	row.Wing = optPtr(r.Wing)
	return row
}

// nameOrCode is the name the game gave a thing, in its language, or its code
// when it gave none.
func nameOrCode(name commander.Opt[string], code string) string {
	if name.Given && name.Value != "" {
		return name.Value
	}
	return code
}

// optPtr returns a pointer to an optional value, or nil when it is not
// given.
func optPtr[T any](o commander.Opt[T]) *T {
	if !o.Given {
		return nil
	}
	return ptr(o.Value)
}
