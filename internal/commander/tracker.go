package commander

import (
	"context"
	"slices"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// Tracker brings the player's state up to date inside each question asked
// of it, and hands out copies.
//
// Every question runs the same five steps, through one function (ask), so
// that no question can skip one. Under the lock:
//
//  1. Read what is new: the source's Newer. The first call reads the newest
//     file from its start. A question whose needs depend on the clock adds
//     them, built from one reading of it. Then read the side files whose time a need
//     depends on: ModulesInfo.json, for a question that reads it. A file
//     present adds, for that call, the need of the ship at its time
//     (powerFileNeeds). Each side file is read once in a call, and always
//     after the journal.
//  2. Reach back while a need of the question is not met: the source's
//     Older, one file at a time, until every need is met, the source has no
//     older file, or the next file is more than LookBack older than the
//     newest. The walk ends with an error when the call's context ends.
//     The needs are tested against the state built from every batch held,
//     so the walk applies the events held before each test.
//  3. Apply the events in order. When step 2 brought older files, the state
//     is rebuilt by replaying every batch held, oldest first. This is the
//     same apply the walk runs, so what the needs saw is what is served.
//  4. Read the other side files the question needs, and judge each one,
//     with the one read in step 1, against the state. A file read in step 1
//     is judged as it was read, never read again.
//  5. Copy out the part asked for, with the facts every view carries.
//
// Later cycles add a question by adding its needs, its part of the state and
// its view. They do not write a second path through the steps.
//
// The decoded events of the files read are kept for the life of the
// process, so that a deeper walk can replay them. Nothing is written to
// disk.
//
// The state and the source's read position sit behind one lock, and the
// Tracker is the source's only caller. A call that waits for the lock gives
// up when its context ends. No goroutine is started.
type Tracker struct {
	src  Source
	now  func() time.Time
	lock chan struct{} // holds one token while the lock is free

	// Guarded by lock.
	held    []Batch // every batch handed over, oldest first
	pending []Batch // batches held but not applied yet
	stale   bool    // older batches were added: the state must be rebuilt
	ended   Known   // why the walk ended, NotInJournals or BeyondLookBack; zero while it can go on
	state   *State
}

// NewTracker returns a Tracker over src, which it is the only caller of.
// now is the clock every view's TakenAt and age come from; it must not be
// nil. NewTracker reads nothing.
func NewTracker(src Source, now func() time.Time) *Tracker {
	t := &Tracker{
		src:   src,
		now:   now,
		lock:  make(chan struct{}, 1),
		state: NewState(),
	}
	t.lock <- struct{}{}
	return t
}

// Status answers who, where and in what the player is, and with how many
// credits. It needs a login, a place and the ship, and reads Status.json.
// Its Meta warns when the credits are the login's balance.
func (t *Tracker) Status(ctx context.Context) (StatusView, error) {
	return ask(ctx, t, question[StatusView]{
		needs:  statusNeeds,
		status: true,
		take: func(r reading) StatusView {
			name, _ := r.state.Commander()
			meta := r.meta
			meta.Warnings = append(meta.Warnings, creditsWarnings(r.status.credits)...)
			return StatusView{
				Meta:       meta,
				Commander:  name,
				Place:      r.state.Place(),
				Ship:       r.state.Ship(),
				Credits:    r.status.credits,
				LegalState: r.status.legal,
			}
		},
	})
}

// Place answers where the player is. It needs a login and a place, and
// reads no side file.
func (t *Tracker) Place(ctx context.Context) (PlaceView, error) {
	return ask(ctx, t, question[PlaceView]{
		needs: placeNeeds,
		take: func(r reading) PlaceView {
			return PlaceView{Meta: r.meta, Place: r.state.Place()}
		},
	})
}

// Loadout answers what is fitted to the ship the player flies, what its
// modules draw and what its power plant gives. It needs a login, the ship
// and the loadout of the ship, and reads ModulesInfo.json; when the file is
// present it also needs the ship at the file's time, so the walk reaches
// back until the journals held show the ship at or before it. The answer
// does not depend on what was asked before.
func (t *Tracker) Loadout(ctx context.Context) (LoadoutView, error) {
	return ask(ctx, t, question[LoadoutView]{
		needs:       loadoutNeeds,
		modulePower: true,
		take:        loadoutOfTheShipFlown,
	})
}

// loadoutOfTheShipFlown copies out the view of Loadout: the ship flown, its
// loadout and its power, with the warnings of the loadout.
func loadoutOfTheShipFlown(r reading) LoadoutView {
	l := r.state.CurrentLoadout()
	p := withPower(&l, r.power)
	meta := r.meta
	meta.Warnings = append(meta.Warnings, loadoutWarnings(l)...)
	return LoadoutView{Meta: meta, Whose: TheShipFlown, Ship: r.state.Ship(), Loadout: l, Power: p}
}

// LoadoutOfShip answers what is fitted to one of the player's ships, named by
// its id, and what its power plant gives. Which of the four cases of
// whoseShip the id is of is decided after the walk: for the ship flown the
// view is what Loadout gives; for a ship in storage it is the stored ship, the
// loadout held under its id and its capacity, with a draw of NotTheShipFlown
// and no warning of ModulesInfo.json; for the other two it holds no ship, no
// loadout and no power. Its needs are those of Loadout joined with those of
// StoredShips, so the walk reads every journal file inside the look-back, and
// the answer does not depend on what was asked before. It reads
// ModulesInfo.json, as Loadout does, since the id may be the ship flown's.
func (t *Tracker) LoadoutOfShip(ctx context.Context, id ShipID) (LoadoutView, error) {
	return ask(ctx, t, question[LoadoutView]{
		needs:       loadoutOfShipNeeds,
		modulePower: true,
		take: func(r reading) LoadoutView {
			whose, ship, l := r.state.shipNamed(id, r.meta.TakenAt)
			switch whose {
			case TheShipFlown:
				return loadoutOfTheShipFlown(r)
			case ShipInStorage:
				p := storedShipPower(&l)
				meta := r.metaOfNoSideFile()
				meta.Warnings = append(meta.Warnings, loadoutWarnings(l)...)
				return LoadoutView{Meta: meta, Whose: whose, Ship: ship, Loadout: l, Power: p}
			}
			return LoadoutView{Meta: r.metaOfNoSideFile(), Whose: whose}
		},
	})
}

// Route answers the route plotted in the galaxy map, from where the player
// is. It needs a login and a place, because jumps left are counted from
// the player's system, and reads NavRoute.json.
func (t *Tracker) Route(ctx context.Context) (RouteView, error) {
	return ask(ctx, t, question[RouteView]{
		needs: routeNeeds,
		route: true,
		take: func(r reading) RouteView {
			return RouteView{Meta: r.meta, Route: r.route}
		},
	})
}

// Materials answers what materials the player holds: the game's last full
// list, with every later change applied. It needs a login, because the game
// writes the list at every login, and reads no side file. Its Meta warns when
// the Powerplay rank changed since the list.
func (t *Tracker) Materials(ctx context.Context) (MaterialsView, error) {
	return ask(ctx, t, question[MaterialsView]{
		needs: materialsNeeds,
		take: func(r reading) MaterialsView {
			m := r.state.Materials()
			meta := r.meta
			meta.Warnings = append(meta.Warnings, materialsWarnings(m)...)
			return MaterialsView{Meta: meta, Materials: m}
		},
	})
}

// Engineers answers the player's progress with the engineers: the game's
// last list, with every single line merged since. It needs a login, because
// the game writes the list at every login, and reads no side file.
func (t *Tracker) Engineers(ctx context.Context) (EngineersView, error) {
	return ask(ctx, t, question[EngineersView]{
		needs: engineersNeeds,
		take: func(r reading) EngineersView {
			return EngineersView{Meta: r.meta, Engineers: r.state.Engineers()}
		},
	})
}

// Ranks answers the player's pilot ranks: the game's last lists of the
// ranks and of the progress toward the next, with every promotion since. It
// needs a login, because the game writes both lists at every login, and
// reads no side file. Its Meta warns of a rank the rank names table lacks.
func (t *Tracker) Ranks(ctx context.Context) (RanksView, error) {
	return ask(ctx, t, question[RanksView]{
		needs: ranksNeeds,
		take: func(r reading) RanksView {
			ranks := r.state.Ranks()
			meta := r.meta
			meta.Warnings = append(meta.Warnings, rankWarnings(ranks)...)
			return RanksView{Meta: meta, Ranks: ranks, Reputation: r.state.Reputation()}
		},
	})
}

// Pledge answers the player's Powerplay pledge: the Power, the rank and the
// merits as the last lines of the pledge give them, the merits the next rank
// takes, and the merits of the cycle that holds the Tracker's clock. It needs
// a login, the pledge with its figures, which with no line of the pledge in
// reach walks back to the look-back cap or the oldest file, and the journal
// files since the cycle began, a need built for the call from the clock. The
// clock is read for the need before the view's TakenAt, so across a
// turn-over the walk reaches at least as far back as the view needs. It reads
// no side file. The answer does not depend on what was asked before.
func (t *Tracker) Pledge(ctx context.Context) (PledgeView, error) {
	return ask(ctx, t, question[PledgeView]{
		needs:     pledgeNeeds,
		callNeeds: pledgeCallNeeds,
		take: func(r reading) PledgeView {
			return PledgeView{Meta: r.meta, Pledge: r.state.Pledge(r.meta.TakenAt)}
		},
	})
}

// Politics answers the politics of the system the player is in, as the game
// wrote them in its last line that placed the player there, with what the
// Powerplay pledge adds. It needs a login, a place and the pledged Power,
// which with no line of the pledge in reach walks back to the look-back cap
// or the oldest file, and reads no side file. The answer does not depend on
// what was asked before.
func (t *Tracker) Politics(ctx context.Context) (PoliticsView, error) {
	return ask(ctx, t, question[PoliticsView]{
		needs: politicsNeeds,
		take: func(r reading) PoliticsView {
			return PoliticsView{Meta: r.meta, Politics: r.state.Politics()}
		},
	})
}

// Signals answers which signals the game has listed for the system the
// player is in, since the commander's last login. It needs a login alone,
// because a login empties the signals, and reads no side file. A signal
// source's expiry is judged by the Tracker's clock. The answer does not
// depend on what was asked before. Its Meta carries no warning about a row:
// an answer adds SignalWarnings of the rows it shows.
func (t *Tracker) Signals(ctx context.Context) (SignalsView, error) {
	return ask(ctx, t, question[SignalsView]{
		needs: signalsNeeds,
		take: func(r reading) SignalsView {
			return SignalsView{Meta: r.meta, Signals: r.state.Signals(r.meta.TakenAt)}
		},
	})
}

// Missions answers which missions the player has: the game's last list, with
// every line since applied, each with the details of its acceptance. It
// needs a login, the login's mission list and the acceptance of each mission
// the list names as open, which the walk back looks for in older files, and
// reads no side file. A mission's status is judged by the Tracker's clock:
// one past its expiry is expired. Its Meta warns of missions shown without
// their details.
func (t *Tracker) Missions(ctx context.Context) (MissionsView, error) {
	return ask(ctx, t, question[MissionsView]{
		needs: missionsNeeds,
		take: func(r reading) MissionsView {
			m := r.state.Missions(r.meta.TakenAt)
			meta := r.meta
			meta.Warnings = append(meta.Warnings, missionWarnings(m)...)
			return MissionsView{Meta: meta, Missions: m}
		},
	})
}

// Vouchers answers how much the player holds in unclaimed bounties and
// combat bonds, by faction: an estimate, from the awards and redemptions the
// journals hold since the last death. It needs a login and the vouchers
// since the last death, which with no death in reach walks back to the
// look-back cap or the oldest file, and reads no side file. Its Meta warns of
// redemptions that named no faction.
func (t *Tracker) Vouchers(ctx context.Context) (VouchersView, error) {
	return ask(ctx, t, question[VouchersView]{
		needs: vouchersNeeds,
		take: func(r reading) VouchersView {
			v := r.state.Vouchers()
			meta := r.meta
			meta.Warnings = append(meta.Warnings, voucherWarnings(v)...)
			return VouchersView{Meta: meta, Vouchers: v}
		},
	})
}

// FinesAndBounties answers what fines and bounties are on the player: an
// estimate by faction and system from the crime and payment lines of the old
// form, and the records of what the crime lines of the new form wrote. It
// needs a login and every journal file inside the look-back, so the walk goes
// on to the look-back cap or the oldest file, and reads no side file. The
// answer does not depend on what was asked before. Its Meta warns of crime
// lines not read, payments that matched nothing and deaths not followed.
func (t *Tracker) FinesAndBounties(ctx context.Context) (FinesAndBountiesView, error) {
	return ask(ctx, t, question[FinesAndBountiesView]{
		needs: finesAndBountiesNeeds,
		take: func(r reading) FinesAndBountiesView {
			v := r.state.FinesAndBounties()
			meta := r.meta
			meta.Warnings = append(meta.Warnings, crimeWarnings(v)...)
			return FinesAndBountiesView{Meta: meta, FinesAndBounties: v}
		},
	})
}

// Trades answers which market purchases and sales the player made: every
// trade line of the current commander inside the look-back, each with the
// station, its government, the system and its security as they were when the
// line was written. It needs a login and every journal file inside the
// look-back, so the walk goes on to the look-back cap or the oldest file, and
// reads no side file. The answer does not depend on what was asked before.
// Its Meta carries no warning of its own.
func (t *Tracker) Trades(ctx context.Context) (TradesView, error) {
	return ask(ctx, t, question[TradesView]{
		needs: tradesNeeds,
		take: func(r reading) TradesView {
			return TradesView{Meta: r.meta, MarketTrades: r.state.Trades()}
		},
	})
}

// Exobiology answers what the player sampled, analysed and sold of the life
// on bodies, and what the surface scanner found there: the exobiology ledger
// of the current commander, for the bodies a query keeps, with the totals of
// the analysed species not sold and the sale items matched to no analysis.
// It needs a login and every journal file inside the look-back, so the walk
// goes on to the look-back cap or the oldest file, and reads no side file.
// The answer does not depend on what was asked before. Its Meta carries no
// warning of its own. The query is not changed.
func (t *Tracker) Exobiology(ctx context.Context, q ExobiologyQuery) (ExobiologyView, error) {
	return ask(ctx, t, question[ExobiologyView]{
		needs: exobiologyNeeds,
		take: func(r reading) ExobiologyView {
			return ExobiologyView{Meta: r.meta, Exobiology: r.state.Exobiology(q)}
		},
	})
}

// Statistics answers the game's own lifetime statistics of the player: its
// last line of them, whole, as of that line's time. It needs a login and a
// statistics line of the current commander, which the walk back looks for in
// older files when the newest login has not written its own, and reads no side
// file. The answer does not depend on what was asked before. Its Meta carries
// no warning of its own. ChooseStatistics picks the sections an answer shows.
func (t *Tracker) Statistics(ctx context.Context) (StatisticsView, error) {
	return ask(ctx, t, question[StatisticsView]{
		needs: statisticsNeeds,
		take: func(r reading) StatisticsView {
			return StatisticsView{Meta: r.meta, Statistics: r.state.Statistics()}
		},
	})
}

// FactionReputation answers the player's reputation with the minor factions a
// query keeps: the last figure the place lines inside the look-back gave for
// each, with the system and the time of its line. It needs a login and every
// journal file inside the look-back, so the walk goes on to the look-back cap
// or the oldest file, and reads no side file. The answer does not depend on
// what was asked before. Its Meta carries no warning of its own. The query is
// not changed.
func (t *Tracker) FactionReputation(ctx context.Context, q FactionReputationQuery) (FactionReputationView, error) {
	return ask(ctx, t, question[FactionReputationView]{
		needs: factionReputationNeeds,
		take: func(r reading) FactionReputationView {
			return FactionReputationView{Meta: r.meta, Factions: r.state.FactionReputation(q)}
		},
	})
}

// EngineeringInputs answers what an engineering plan starts from: the loadout
// of the ship the player flies, the materials held and the progress with the
// engineers. The three come from one snapshot, through the one path every
// question runs, so they cannot be from different moments. Its needs are
// those of Loadout, Materials and Engineers together, and it reads no side
// file. Its Meta warns, as that of Materials does, when the Powerplay rank
// changed since the list of materials.
func (t *Tracker) EngineeringInputs(ctx context.Context) (EngineeringInputsView, error) {
	return ask(ctx, t, question[EngineeringInputsView]{
		needs: engineeringInputsNeeds,
		take: func(r reading) EngineeringInputsView {
			return engineeringInputsOf(r, TheShipFlown, r.state.Ship(), r.state.CurrentLoadout())
		},
	})
}

// EngineeringInputsOfShip answers what an engineering plan for one of the
// player's ships, named by its id, starts from: that ship's loadout, the
// materials held and the progress with the engineers, from one snapshot, as
// EngineeringInputs. The ship and the loadout are those of LoadoutOfShip for
// the same id; the materials and the engineers, with their warnings, are what
// EngineeringInputs gives whatever the ship. Its needs are those of
// EngineeringInputs joined with those of StoredShips, so the walk reads every
// journal file inside the look-back, and the answer does not depend on what
// was asked before. It reads no side file.
func (t *Tracker) EngineeringInputsOfShip(ctx context.Context, id ShipID) (EngineeringInputsView, error) {
	return ask(ctx, t, question[EngineeringInputsView]{
		needs: engineeringInputsOfShipNeeds,
		take: func(r reading) EngineeringInputsView {
			whose, ship, l := r.state.shipNamed(id, r.meta.TakenAt)
			return engineeringInputsOf(r, whose, ship, l)
		},
	})
}

// engineeringInputsOf copies out a view of what an engineering plan starts
// from, for a ship and its loadout: the materials and the engineers are the
// player's, with the warnings of the materials.
func engineeringInputsOf(r reading, whose WhoseShip, ship ShipIdentity, l Loadout) EngineeringInputsView {
	m := r.state.Materials()
	meta := r.meta
	meta.Warnings = append(meta.Warnings, materialsWarnings(m)...)
	return EngineeringInputsView{
		Meta:      meta,
		Whose:     whose,
		Ship:      ship,
		Loadout:   l,
		Materials: m,
		Engineers: r.state.Engineers(),
	}
}

// Cargo answers which ship the player flies, what its hold holds, how much
// room is left in it, how much of it is stolen, and the player's legal state,
// the ship and its hold from one snapshot. It needs a login,
// the ship and the loadout of the current ship, because the hold's size is
// on the loadout line, which after a login on foot is in an older file. It
// reads Status.json, for the legal state, and Cargo.json.
func (t *Tracker) Cargo(ctx context.Context) (CargoView, error) {
	return ask(ctx, t, question[CargoView]{
		needs:  cargoNeeds,
		status: true,
		cargo:  true,
		take: func(r reading) CargoView {
			capacity, w := r.state.holdCapacity()
			meta := r.meta
			meta.Warnings = append(meta.Warnings, w...)
			return CargoView{
				Meta:       meta,
				Ship:       r.state.Ship(),
				Cargo:      r.cargo,
				Capacity:   capacity,
				RoomT:      roomIn(r.cargo, capacity),
				LegalState: r.status.legal,
			}
		},
	})
}

// JumpShip answers what a jump of one of the player's ships depends on: of the
// ship flown with no id, or of the ship an id names. Which of the four cases of
// whoseShip the id is of is decided after the walk. For the ship flown the view
// is the same with its id and with none; for a ship in storage it is the stored
// ship and the figures of the loadout held under its id, with a hold of
// JumpShipNotFlown and no warning of Cargo.json; for the other two it holds no
// ship and no figure.
//
// With no id it needs what Loadout needs, but for the ship at the power file's
// time, and the hold of the ship flown; with one it needs what LoadoutOfShip
// needs, but for the same, so the walk reads every journal file inside the
// look-back. The answer does not depend on what was asked before. It reads
// Cargo.json and no other side file.
func (t *Tracker) JumpShip(ctx context.Context, id Opt[ShipID]) (JumpShipView, error) {
	needs := jumpShipNeeds
	if id.Given {
		needs = loadoutOfShipNeeds
	}
	return ask(ctx, t, question[JumpShipView]{
		needs: needs,
		cargo: true,
		take:  func(r reading) JumpShipView { return jumpShipOf(r, id) },
	})
}

// Market answers the commodity market the player last opened, from
// Market.json, of whatever station it is, and whether the player is at that
// station now, judged by market id alone. It needs a login and a place, the
// place because the player's station is judged against it, and, when the
// player is at a station whose market id the state does not hold, every older
// journal file back to the line that gives it, or to the look-back cap: a
// line of the same station that gives no market id, as an on-foot login in a
// station, keeps the one held, so without that need the answer would depend
// on what was asked before. No need depends on the file's time. It reads
// Market.json alone, and no other question reads it.
func (t *Tracker) Market(ctx context.Context) (MarketView, error) {
	return ask(ctx, t, question[MarketView]{
		needs:  marketNeeds,
		market: true,
		take: func(r reading) MarketView {
			return MarketView{Meta: r.meta, Market: r.market}
		},
	})
}

// StoredModules answers what modules the player has in storage, and where:
// the game's last list, with every store, retrieval, purchase, sale and
// fetch since applied. It needs a login, the last list of stored modules,
// which the game writes only in outfitting, and every journal file inside
// the look-back, so the walk goes on to the look-back cap or the oldest file
// whatever the newest file holds: a station's name, the destination of a
// module in transit and whether a ship was redeemed can come from lines
// older than the list. The answer does not depend on what was asked before.
// It reads no side file. A module's arrival is judged by the Tracker's
// clock.
func (t *Tracker) StoredModules(ctx context.Context) (StoredModulesView, error) {
	return ask(ctx, t, question[StoredModulesView]{
		needs: storedModulesNeeds,
		take: func(r reading) StoredModulesView {
			return StoredModulesView{Meta: r.meta, StoredModules: r.state.StoredModules(r.meta.TakenAt)}
		},
	})
}

// StoredShips answers where the player's ships are stored, and which ship the
// player flies: the game's last list, with every swap, purchase, sale,
// transfer and redemption since applied. It needs a login, the last list of
// stored ships, which the game writes only at a shipyard, the ship flown, and
// every journal file inside the look-back, so the walk goes on to the
// look-back cap or the oldest file whatever the newest file holds: a
// station's name, the destination of a ship in transit and a stored ship's
// name and ident can come from lines older than the list. The answer does
// not depend on what was asked before. It reads no side file. A ship's
// arrival is judged by the Tracker's clock.
func (t *Tracker) StoredShips(ctx context.Context) (StoredShipsView, error) {
	return ask(ctx, t, question[StoredShipsView]{
		needs: storedShipsNeeds,
		take: func(r reading) StoredShipsView {
			return StoredShipsView{Meta: r.meta, Flying: r.state.Ship(), StoredShips: r.state.StoredShips(r.meta.TakenAt)}
		},
	})
}

// question is what one Tracker method asks: the needs its walk must meet,
// the side files it reads, and how it copies its part out.
type question[V any] struct {
	needs       []Need
	status      bool // reads Status.json
	modulePower bool // reads ModulesInfo.json, in step 1: a need depends on its time
	route       bool // reads NavRoute.json
	cargo       bool // reads Cargo.json
	market      bool // reads Market.json
	// callNeeds, when set, adds needs built for the call from the Tracker's
	// clock, read once before the walk.
	callNeeds func(now time.Time) []Need
	// take copies the part asked for out of r. It runs under the lock, and
	// what it returns must share nothing with the state.
	take func(r reading) V
}

// reading is what step 5 copies a view from.
type reading struct {
	state  *State
	status statusJudgement // zero unless the question reads Status.json
	power  powerJudgement  // zero unless the question reads ModulesInfo.json
	route  PlottedRoute    // zero unless the question reads NavRoute.json
	cargo  Cargo           // zero unless the question reads Cargo.json
	market Market          // zero unless the question reads Market.json
	meta   Meta
	// ofNoSideFile are the warnings of meta that come of no side file: those
	// of the state and of the game's version.
	ofNoSideFile []Warning
}

// metaOfNoSideFile returns the view's Meta without the warnings of the side
// files the question read: that of a view that uses none of them, such as a
// view of a ship in storage, for which ModulesInfo.json is not used.
func (r reading) metaOfNoSideFile() Meta {
	m := r.meta
	m.Warnings = slices.Clone(r.ofNoSideFile)
	return m
}

// ask runs the five steps for one question. It is the only path through
// them.
func ask[V any](ctx context.Context, t *Tracker, q question[V]) (V, error) {
	var zero V
	if err := t.acquire(ctx); err != nil {
		return zero, err
	}
	defer t.release()

	var counts ReadCounts
	// 1. Read what is new, then the side files a need depends on.
	bs, err := t.src.Newer(ctx)
	if err != nil {
		return zero, err
	}
	t.held = append(t.held, bs...)
	t.pending = append(t.pending, bs...)
	for _, b := range bs {
		counts.add(b)
	}
	needs := q.needs
	if q.callNeeds != nil {
		needs = append(slices.Clip(needs), q.callNeeds(t.now())...)
	}
	var power SideFile[ModulePower]
	if q.modulePower {
		if power, err = t.src.ModulePower(ctx); err != nil {
			return zero, err
		}
		needs = append(slices.Clip(needs), powerFileNeeds(power)...)
	}
	// 2. Reach back while a need is not met.
	if err := t.walk(ctx, needs, &counts); err != nil {
		return zero, err
	}
	// 3. Apply the events in order.
	t.apply()
	// 4. Read the other side files the question needs, and judge them all.
	r := reading{state: t.state}
	var sideWarnings []Warning
	if q.status {
		f, err := t.src.Status(ctx)
		if err != nil {
			return zero, err
		}
		r.status = t.state.judgeStatus(f)
		sideWarnings = append(sideWarnings, r.status.warnings...)
	}
	if q.modulePower {
		r.power = t.state.judgePower(power)
		sideWarnings = append(sideWarnings, r.power.warnings...)
	}
	if q.route {
		f, err := t.src.Route(ctx)
		if err != nil {
			return zero, err
		}
		var w []Warning
		r.route, w = t.state.judgeRoute(f)
		sideWarnings = append(sideWarnings, w...)
	}
	if q.cargo {
		f, err := t.src.Cargo(ctx)
		if err != nil {
			return zero, err
		}
		var w []Warning
		r.cargo, w = t.state.judgeCargo(f)
		sideWarnings = append(sideWarnings, w...)
	}
	if q.market {
		f, err := t.src.Market(ctx)
		if err != nil {
			return zero, err
		}
		var w []Warning
		r.market, w = t.state.judgeMarket(f)
		sideWarnings = append(sideWarnings, w...)
	}
	// 5. Copy out the part asked for.
	r.ofNoSideFile = slices.Concat(t.state.Warnings(), gameVersionWarnings(t.held))
	r.meta = Meta{
		AsOf:          t.state.AsOf(),
		TakenAt:       t.now(),
		Game:          t.state.Game(),
		LoginArriving: t.state.LoginArriving(),
		Warnings:      slices.Concat(r.ofNoSideFile, sideWarnings),
		Counts:        counts,
	}
	return q.take(r), nil
}

// gameVersionWarnings is what every view's Meta says of the game's version:
// a WarnGameNewerThanChecked when the newest journal file held, whose batch
// is the last held, has a known header whose version is of a newer update
// than the one the server was checked against, and nothing otherwise. A
// header not known and a file of the Legacy galaxy give nothing.
func gameVersionWarnings(held []Batch) []Warning {
	if len(held) == 0 {
		return nil
	}
	h := held[len(held)-1].Header
	if !h.Known || isLegacy(h) || !gamedata.NewerUpdateThanChecked(h.GameVersion) {
		return nil
	}
	return []Warning{{Kind: WarnGameNewerThanChecked}}
}

// walk asks the source for older files, one at a time, while a need is not
// met. The needs are tested against the state of every batch held, so it
// brings the state up to them before each test. Each file it takes is held,
// and makes the state stale. It ends for good when the source has no older
// file, or at the look-back cap: the file past the cap is not used.
func (t *Tracker) walk(ctx context.Context, needs []Need, counts *ReadCounts) error {
	for t.ended == 0 {
		t.apply()
		if allFound(needs, t.state, t.held) {
			return nil
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		b, ok, err := t.src.Older(ctx)
		if err != nil {
			return err
		}
		if !ok {
			t.ended = NotInJournals
			return nil
		}
		if n := len(t.held); n > 0 && t.held[n-1].File.NameTime.Sub(b.File.NameTime) > LookBack {
			t.ended = BeyondLookBack
			return nil
		}
		t.held = append([]Batch{b}, t.held...)
		t.stale = true
		counts.add(b)
	}
	return nil
}

// apply brings the state up to the batches held: it replays them all when
// older ones were added, and applies the new ones otherwise. With nothing
// new held it changes nothing but the reason a part was not found.
func (t *Tracker) apply() {
	if t.stale {
		t.state = replay(t.held)
		t.stale = false
	} else {
		for _, b := range t.pending {
			t.state.ApplyBatch(b)
		}
	}
	t.pending = nil
	t.state.missing = NotInJournals
	if t.ended != 0 {
		t.state.missing = t.ended
	}
	t.state.walkGoesOn = t.ended == 0
}

// acquire takes the lock, or gives up when ctx ends first. A call whose
// context has ended does not run, even when the lock is free.
func (t *Tracker) acquire(ctx context.Context) error {
	select {
	case <-t.lock:
	case <-ctx.Done():
		return ctx.Err()
	}
	if err := ctx.Err(); err != nil {
		t.release()
		return err
	}
	return nil
}

// release gives the lock back.
func (t *Tracker) release() { t.lock <- struct{}{} }

// add counts what a batch read.
func (c *ReadCounts) add(b Batch) {
	c.Lines += b.Lines
	c.Dropped += b.Dropped
	c.FilesWalked++
}
