package commander

import (
	"cmp"
	"slices"
	"strings"
	"time"
)

// The player's missions, and the rules that keep them between the game's own
// lists. Each rule is a row of docs/plan-milestone-2.md (in git at 2ee39ee), section 5.4
// ("Engineers, missions, ranks and vouchers"), or a rule of the missions,
// ranks and vouchers cycle's plan:
//
//   - A mission's details come from its acceptance, the one line that states
//     them. An acceptance adds the mission with every field kept, and with
//     its origin: the system and the station the player was in when the line
//     was written, from the place the state held then.
//   - A completion, a failure or an abandonment removes the mission.
//   - A redirect sets the destination, and the status, each time: redirected
//     to its origin, the mission is ready to hand in; anywhere else, it is
//     active. A mission whose acceptance is not held has no origin, so a
//     redirect of it changes nothing.
//   - A cargo depot line sets how many units are collected and delivered,
//     and of how many.
//   - The login's mission list is the game's own word on what is still open.
//     A mission held that the list does not name is dropped. One it names as
//     complete is ready to hand in; one it names as failed is failed; one it
//     names as active keeps the status held. A mission it names that is not
//     held is added as a stub: its id, its name, its title and its expiry,
//     with no details. A mission that is held keeps its details.
//   - A mission whose acceptance gave no title, or an empty one, takes the
//     title of its entry in the list: a list sets a title it gives and keeps
//     one it leaves out.
//   - A station's name is held as the lines give it, and compared so; a view
//     shows the origin and the destination by the name shown (storage.go).
//   - The walk back looks for the acceptance of a stub the list named as
//     active or complete, and not of one it named as failed: while older
//     files are left, a failed stub's details are not looked for, and
//     otherwise not found for the reason the walk ended.
//   - A stub's expiry is the time of the list plus its seconds left. Seconds
//     left of 0 mean no expiry is known.
//   - A mission past its expiry is shown as expired, whatever its status
//     was, because the game fails a mission at its expiry before the journal
//     says so. The clock is the one the view is taken at.
//
// The missions are kept by commander, as every part of the state is.

// MaxMissionRows is the most missions a view lists.
const MaxMissionRows = 30

// MissionStatus is where a mission stands, by this project's name for it.
type MissionStatus string

// The statuses of a mission.
const (
	// MissionIsActive is a mission still to be done.
	MissionIsActive MissionStatus = "active"
	// MissionIsReadyToHandIn is a mission whose work is done: the game named
	// it complete, or sent the player back to where it was taken.
	MissionIsReadyToHandIn MissionStatus = "ready_to_hand_in"
	// MissionIsFailed is a mission the game named failed.
	MissionIsFailed MissionStatus = "failed"
	// MissionIsExpired is a mission past its expiry, by the clock: the game
	// fails it then, before the journal says so.
	MissionIsExpired MissionStatus = "expired"
)

// AllMissionStatuses returns the closed list of statuses: active,
// ready_to_hand_in, failed, expired. Each call returns a new slice.
func AllMissionStatuses() []MissionStatus {
	return []MissionStatus{MissionIsActive, MissionIsReadyToHandIn, MissionIsFailed, MissionIsExpired}
}

// ListedMission is one mission of a login's mission list.
type ListedMission struct {
	ID   MissionID   // MissionID
	Name Opt[string] // Name: the mission's code
	// Title is Name_Localised: the title the game gives the mission, in the
	// game's language, beside its code.
	Title Opt[string]
	// SecondsLeft is Expires: the seconds left to the mission's expiry when
	// the list was written. 0 means no expiry is known.
	SecondsLeft Opt[int64]
}

// MissionLists are the three lists of a login's Missions line.
type MissionLists struct {
	Active   []ListedMission
	Failed   []ListedMission
	Complete []ListedMission
}

// MissionAccepted is a MissionAccepted line: the player took a mission. It is
// the one line that states a mission's details. Target, which can name a
// pilot, is never read.
type MissionAccepted struct {
	Stamp
	ID                    MissionID   // MissionID
	Name                  Opt[string] // Name: the mission's code
	Title                 Opt[string] // LocalisedName: the title the game gives it, in the game's language
	Faction               Opt[string] // the faction that gave it
	DestinationSystem     Opt[string]
	DestinationStation    Opt[string]
	DestinationSettlement Opt[string]
	Expiry                Opt[time.Time] // Expiry, in UTC
	Reward                Opt[int64]     // credits
	Commodity             Opt[string]    // the commodity's code
	CommodityName         Opt[string]    // Commodity_Localised
	Count                 Opt[int]       // how many units of the commodity
	KillCount             Opt[int]
	TargetType            Opt[string]
	TargetTypeName        Opt[string] // TargetType_Localised
	TargetFaction         Opt[string]
	Wing                  Opt[bool]
}

// MissionEnd is how a mission ended.
type MissionEnd int

// The ways a mission ends.
const (
	// MissionWasCompleted is a MissionCompleted line: the player handed it in.
	MissionWasCompleted MissionEnd = iota + 1
	// MissionWasFailed is a MissionFailed line.
	MissionWasFailed
	// MissionWasAbandoned is a MissionAbandoned line.
	MissionWasAbandoned
)

// MissionEnded is a MissionCompleted, MissionFailed or MissionAbandoned line:
// the mission is over.
type MissionEnded struct {
	Stamp
	ID  MissionID
	How MissionEnd
}

// MissionRedirected is a MissionRedirected line: the game sent the mission to
// another destination, often back to where it was taken.
type MissionRedirected struct {
	Stamp
	ID         MissionID
	NewSystem  Opt[string] // NewDestinationSystem
	NewStation Opt[string] // NewDestinationStation
}

// MissionCargoMoved is a CargoDepot line: units of a mission's cargo were
// collected or delivered.
type MissionCargoMoved struct {
	Stamp
	ID        MissionID
	Collected Opt[int] // ItemsCollected
	Delivered Opt[int] // ItemsDelivered
	Total     Opt[int] // TotalItemsToDeliver
}

// heldMissions is one commander's missions: the last list, with every line
// since applied.
type heldMissions struct {
	listed bool      // a mission list has been applied
	listAt time.Time // the time of the last list
	byID   map[MissionID]*heldMission
}

// heldMission is what is held of one mission.
type heldMission struct {
	accepted Opt[MissionAccepted] // the acceptance; not given for a stub
	name     Opt[string]          // a stub's name, from the list
	// listTitle is the title the last list that gave one gave the mission;
	// it is shown when the acceptance gave none.
	listTitle Opt[string]
	// listedAs is the list a stub was added from; only a stub needs its
	// acceptance found when that list is the active or the complete one.
	listedAs MissionStatus
	status   MissionStatus // active, ready to hand in or failed
	expiry   Opt[time.Time]

	originSystem, originStation             Opt[string]
	destSystem, destStation, destSettlement Opt[string]
	collected, delivered, totalToDeliver    Opt[int]
}

// missions returns the map, made when it is needed.
func (h *heldMissions) missions() map[MissionID]*heldMission {
	if h.byID == nil {
		h.byID = map[MissionID]*heldMission{}
	}
	return h.byID
}

// accept applies an acceptance: the mission is held with every field it
// gives and the origin given.
func (h *heldMissions) accept(e MissionAccepted, originSystem, originStation Opt[string]) {
	var listTitle Opt[string]
	if m := h.missions()[e.ID]; m != nil {
		listTitle = m.listTitle
	}
	h.byID[e.ID] = &heldMission{
		accepted:       Some(e),
		listTitle:      listTitle,
		status:         MissionIsActive,
		expiry:         e.Expiry,
		originSystem:   originSystem,
		originStation:  originStation,
		destSystem:     e.DestinationSystem,
		destStation:    e.DestinationStation,
		destSettlement: e.DestinationSettlement,
	}
}

// end applies the end of a mission: it is no longer held.
func (h *heldMissions) end(e MissionEnded) { delete(h.byID, e.ID) }

// redirect applies a redirect to a mission whose acceptance is held: the
// destination is the new one, and the status says whether it is the origin.
func (h *heldMissions) redirect(e MissionRedirected) {
	m := h.byID[e.ID]
	if m == nil || !m.accepted.Given {
		return
	}
	m.destSystem, m.destStation, m.destSettlement = e.NewSystem, e.NewStation, Opt[string]{}
	m.status = MissionIsActive
	if m.originSystem.Given && sameName(e.NewSystem, m.originSystem) && sameName(e.NewStation, m.originStation) {
		m.status = MissionIsReadyToHandIn
	}
}

// sameName says whether two names are the same, case aside; a name not given
// is the same as an empty one.
func sameName(a, b Opt[string]) bool { return strings.EqualFold(a.Value, b.Value) }

// cargo applies a cargo depot line to a mission whose acceptance is held.
func (h *heldMissions) cargo(e MissionCargoMoved) {
	m := h.byID[e.ID]
	if m == nil || !m.accepted.Given {
		return
	}
	setOptIfGiven(&m.collected, e.Collected)
	setOptIfGiven(&m.delivered, e.Delivered)
	setOptIfGiven(&m.totalToDeliver, e.Total)
}

func setOptIfGiven[T any](dst *Opt[T], v Opt[T]) {
	if v.Given {
		*dst = v
	}
}

// list applies a login's mission list, written at a time.
func (h *heldMissions) list(at time.Time, l MissionLists) {
	named := map[MissionID]bool{}
	for _, part := range []struct {
		status  MissionStatus
		entries []ListedMission
	}{{MissionIsActive, l.Active}, {MissionIsFailed, l.Failed}, {MissionIsReadyToHandIn, l.Complete}} {
		for _, e := range part.entries {
			named[e.ID] = true
			h.entry(at, part.status, e)
		}
	}
	for id := range h.byID {
		if !named[id] {
			delete(h.byID, id)
		}
	}
	h.listed, h.listAt = true, at
}

// entry applies one entry of a list, named in the list of status.
func (h *heldMissions) entry(at time.Time, status MissionStatus, e ListedMission) {
	var expiry Opt[time.Time]
	if e.SecondsLeft.Given && e.SecondsLeft.Value > 0 {
		expiry = Some(at.Add(time.Duration(e.SecondsLeft.Value) * time.Second))
	}
	m := h.missions()[e.ID]
	if m == nil {
		h.byID[e.ID] = &heldMission{name: e.Name, listTitle: e.Title, listedAs: status, status: status, expiry: expiry}
		return
	}
	setOptIfGiven(&m.listTitle, e.Title)
	if status != MissionIsActive {
		m.status = status
	}
	if !m.accepted.Given {
		m.listedAs = status
		setOptIfGiven(&m.name, e.Name)
	}
	if !m.expiry.Given {
		m.expiry = expiry
	}
}

// needsAcceptance says whether a stub's acceptance is one the walk looks
// for: the list named it as active or complete.
func (m *heldMission) needsAcceptance() bool {
	return !m.accepted.Given && m.listedAs != MissionIsFailed
}

// Mission is one mission, as a view shows it. A part is given only when a
// line gave it. A stub, a mission whose acceptance is not held, has its id,
// name, status and expiry, and nothing else.
type Mission struct {
	ID MissionID
	// Name is the mission's code, from its acceptance or the login's list.
	Name Opt[string]
	// Title is the title the game gives the mission, in the game's language:
	// its acceptance's, or the login's list's when the acceptance gave none
	// or an empty one.
	Title  Opt[string]
	Status MissionStatus
	// Details says whether the mission's acceptance is held, and when it is
	// not, why: the walk back did not find it, or, for a mission the login's
	// list named as failed, did not look for it.
	Details    Known
	AcceptedAt Opt[time.Time]
	Expires    Opt[time.Time]
	Faction    Opt[string]
	// OriginSystem and OriginStation are where the player was when the
	// mission was accepted. OriginStation and DestinationStation are each
	// the name shown (storage.go).
	OriginSystem          Opt[string]
	OriginStation         Opt[string]
	DestinationSystem     Opt[string]
	DestinationStation    Opt[string]
	DestinationSettlement Opt[string]
	Reward                Opt[int64]
	Commodity             Opt[string]
	CommodityName         Opt[string]
	Count                 Opt[int]
	// Collected, Delivered and TotalToDeliver are the last cargo depot
	// line's.
	Collected      Opt[int]
	Delivered      Opt[int]
	TotalToDeliver Opt[int]
	KillCount      Opt[int]
	TargetType     Opt[string]
	TargetTypeName Opt[string]
	TargetFaction  Opt[string]
	Wing           Opt[bool]
}

// Missions is the player's missions: the game's last list, with every line
// since applied. Its values are set only when Known is KnownYes, which is
// once a mission list has been read.
type Missions struct {
	Known Known
	// ListedAt is the time of the game's last mission list.
	ListedAt time.Time
	// Rows are at most MaxMissionRows missions, the earliest expiry first and
	// those with no expiry last.
	Rows []Mission
	// Total is how many missions are held; LeftOut how many of them Rows
	// leaves out.
	Total   int
	LeftOut int
}

// Missions returns the current commander's missions, as they stand at now,
// the clock a mission's expiry is judged by. When no mission list is held
// for them, they are not written yet during a login still arriving, and
// otherwise not found, for the reason the walk back ended. A stub's details
// are not found for the reason the walk back ended; but the acceptance of a
// stub the list named as failed is not one the walk looks for, so while
// older files are left, its details are not looked for. A replay reads it
// one event at a time: just before a line, it is the missions the player had
// then.
func (s *State) Missions(now time.Time) Missions {
	c := s.current
	if c == nil || !c.missions.listed {
		return Missions{Known: s.reason(c, false)}
	}
	rows := make([]Mission, 0, len(c.missions.byID))
	for id, m := range c.missions.byID {
		rows = append(rows, m.view(s.stationShownOpt, id, now, s.stubReason(m)))
	}
	slices.SortFunc(rows, compareMissions)
	out := Missions{Known: KnownYes, ListedAt: c.missions.listAt, Total: len(rows)}
	if len(rows) > MaxMissionRows {
		out.LeftOut = len(rows) - MaxMissionRows
		rows = rows[:MaxMissionRows]
	}
	out.Rows = rows
	return out
}

// stubReason says why a mission's details would not be found: the reason
// the walk back ended; or, for a stub whose acceptance the walk does not look
// for while older files are left, that it was not looked for.
func (s *State) stubReason(m *heldMission) Known {
	if s.walkGoesOn && !m.accepted.Given && !m.needsAcceptance() {
		return NotLookedFor
	}
	return s.missing
}

// view returns a held mission as a view shows it, at now, with the names of
// its stations as shown gives them, which is the State's rule for the name a
// station is shown by. A stub's details are not found for the reason
// missing.
func (m *heldMission) view(shown func(Opt[string]) Opt[string], id MissionID, now time.Time, missing Known) Mission {
	status := m.status
	if m.expiry.Given && now.After(m.expiry.Value) {
		status = MissionIsExpired
	}
	if !m.accepted.Given {
		return Mission{ID: id, Name: m.name, Title: m.listTitle, Status: status, Details: missing, Expires: m.expiry}
	}
	a := m.accepted.Value
	title := a.Title
	if (!title.Given || title.Value == "") && m.listTitle.Given {
		title = m.listTitle
	}
	return Mission{
		ID: id, Name: a.Name, Title: title, Status: status, Details: KnownYes,
		AcceptedAt: Some(a.At), Expires: m.expiry, Faction: a.Faction,
		OriginSystem: m.originSystem, OriginStation: shown(m.originStation),
		DestinationSystem: m.destSystem, DestinationStation: shown(m.destStation), DestinationSettlement: m.destSettlement,
		Reward: a.Reward, Commodity: a.Commodity, CommodityName: a.CommodityName, Count: a.Count,
		Collected: m.collected, Delivered: m.delivered, TotalToDeliver: m.totalToDeliver,
		KillCount: a.KillCount, TargetType: a.TargetType, TargetTypeName: a.TargetTypeName,
		TargetFaction: a.TargetFaction, Wing: a.Wing,
	}
}

// compareMissions orders missions by expiry, the earliest first and those
// with no expiry last; then by when they were accepted, a stub first; then
// by id.
func compareMissions(a, b Mission) int {
	if a.Expires.Given != b.Expires.Given {
		if a.Expires.Given {
			return -1
		}
		return 1
	}
	if c := a.Expires.Value.Compare(b.Expires.Value); c != 0 {
		return c
	}
	if c := a.AcceptedAt.Value.Compare(b.AcceptedAt.Value); c != 0 {
		return c
	}
	return cmp.Compare(a.ID, b.ID)
}

// missionWarnings returns the warnings of the missions shown: how many are
// shown without their details.
func missionWarnings(m Missions) []Warning {
	n := 0
	for _, r := range m.Rows {
		if r.Details != KnownYes {
			n++
		}
	}
	if n == 0 {
		return nil
	}
	return []Warning{{Kind: WarnMissionWithoutDetails, Count: n}}
}

// missionsListed says whether a mission list is held for the current
// commander.
func (s *State) missionsListed() bool {
	return s.current != nil && s.current.missions.listed
}

// acceptancesHeld says whether every mission the current commander's last
// list named as active or complete, and that is still held, has its
// acceptance held.
func (s *State) acceptancesHeld() bool {
	if !s.missionsListed() {
		return false
	}
	for _, m := range s.current.missions.byID {
		if m.needsAcceptance() {
			return false
		}
	}
	return true
}

// here returns where the player is, as an acceptance's origin: the system,
// and the station while docked or on foot.
func (c *commanderState) here() (system, station Opt[string]) {
	if c.hasPlace {
		system = Some(c.place.System)
	}
	if (c.place.Docked || c.place.OnFoot) && c.station != "" {
		station = Some(c.station)
	}
	return system, station
}
