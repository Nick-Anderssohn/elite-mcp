package gamedata

import (
	"slices"
	"strings"
	"testing"
	"unicode"
)

// The ids of the engineers these tests name, as the journal writes them.
const (
	idBillTurner      EngineerID = 300010
	idFelicityFarseer EngineerID = 300100
	idRamTah          EngineerID = 300110
	idTheDweller      EngineerID = 300180
	idLoriJameson     EngineerID = 300230
	idTodMcQuinn      EngineerID = 300260
	idDominoGreen     EngineerID = 400002
	idHeroFerrari     EngineerID = 400003
	idKitFowler       EngineerID = 400004
	idWellingtonBeck  EngineerID = 400005
	idYardenBond      EngineerID = 400009
)

// sentences counts the sentences of a text: each ends with a full stop,
// followed by a space or the end of the text.
func sentences(s string) int {
	return strings.Count(s+" ", ". ")
}

// checkEngineerRows checks what is particular to the engineers table: 38
// rows, 25 who work on ships and 13 on foot; every id reads; every text on
// finding, invitation and unlocking is one or two plain sentences; and every
// ship engineer, and no engineer on foot, says what raises the rank, with no
// digit.
func checkEngineerRows(t *testing.T, rows []row) {
	if len(rows) != 38 {
		t.Errorf("%d rows, want 38", len(rows))
	}
	onFoot := 0
	for _, r := range rows {
		if _, err := parseEngineerID(r.fields["id"]); err != nil {
			t.Errorf("line %d: id %q does not read", r.line, r.fields["id"])
		}
		if r.fields["on_foot"] == "yes" {
			onFoot++
		}
		switch text := r.fields["how_rank_raised"]; {
		case r.fields["on_foot"] == "yes" && text != "":
			t.Errorf("line %d: how_rank_raised of an engineer on foot is %q, want it empty", r.line, text)
		case r.fields["on_foot"] == "no" && text == "":
			t.Errorf("line %d: how_rank_raised of a ship engineer is empty", r.line)
		case strings.ContainsFunc(text, unicode.IsDigit):
			t.Errorf("line %d: how_rank_raised %q holds a digit", r.line, text)
		}
		for _, c := range []string{"how_found", "how_invited", "how_unlocked"} {
			if n := sentences(r.fields[c]); n < 1 || n > 2 || !strings.HasSuffix(r.fields[c], ".") {
				t.Errorf("line %d: %s holds %d sentences, want one or two, each ending with a full stop", r.line, c, n)
			}
		}
	}
	if onFoot != 13 {
		t.Errorf("%d engineers work on foot, want 13", onFoot)
	}
}

// checkEngineerOfferRows checks what is particular to the table of who works
// on what: every offer names an engineer of the engineers table and a module
// group that exist; no on-foot engineer has an offer; every grade is 1 to 5;
// a pair appears once; and every ship engineer has an offer.
func checkEngineerOfferRows(t *testing.T, rows []row) {
	pairs := map[string]bool{}
	offering := map[EngineerID]bool{}
	for _, r := range rows {
		id, err := parseEngineerID(r.fields["engineer_id"])
		if err != nil {
			t.Errorf("line %d: engineer_id %q does not read", r.line, r.fields["engineer_id"])
			continue
		}
		e, ok := EngineerByID(id)
		switch {
		case !ok:
			t.Errorf("line %d: engineer %d is not in the engineers table", r.line, id)
		case e.OnFoot:
			t.Errorf("line %d: %s works on foot and has an offer", r.line, e.Name)
		}
		offering[id] = true
		if g := ModuleGroup(r.fields["module_group"]); !g.Valid() {
			t.Errorf("line %d: %q is not a module group", r.line, g)
		}
		if g := r.fields["max_grade"]; len(g) != 1 || g < "1" || g > "5" {
			t.Errorf("line %d: max_grade %q is not 1 to 5", r.line, g)
		}
		key := engineerOffersDef.keyOf(r)
		if pairs[key] {
			t.Errorf("line %d: the pair %s appears twice", r.line, key)
		}
		pairs[key] = true
	}
	for _, e := range AllEngineers() {
		if !e.OnFoot && !offering[e.ID] {
			t.Errorf("%s works on ships and has no offer", e.Name)
		}
	}
}

// TestEveryEngineerSaysHowToUnlock checks that every engineer has the three
// texts and where to find them.
func TestEveryEngineerSaysHowToUnlock(t *testing.T) {
	all := AllEngineers()
	if len(all) != 38 {
		t.Fatalf("%d engineers, want 38", len(all))
	}
	if !slices.IsSortedFunc(all, func(a, b Engineer) int { return strings.Compare(a.Name, b.Name) }) {
		t.Error("AllEngineers is not in name order")
	}
	for _, e := range all {
		for field, text := range map[string]string{
			"HowFound": e.HowFound, "HowInvited": e.HowInvited, "HowUnlocked": e.HowUnlocked,
			"System": e.System, "Body": e.Body, "Base": e.Base, "Name": e.Name,
		} {
			if strings.TrimSpace(text) == "" {
				t.Errorf("%d: %s is empty", e.ID, field)
			}
		}
	}
}

// TestWhatRaisesTheRank checks what the table says raises the player's rank:
// a text for every ship engineer, none for an engineer on foot, no amounts,
// and for each ship engineer the activities that are theirs.
func TestWhatRaisesTheRank(t *testing.T) {
	t.Run("every_ship_engineer", func(t *testing.T) {
		n := 0
		for _, e := range AllEngineers() {
			if e.OnFoot {
				continue
			}
			n++
			if e.HowRankRaised == "" {
				t.Errorf("%s works on ships and nothing says what raises the rank", e.Name)
			}
		}
		if n != 25 {
			t.Errorf("%d ship engineers, want 25", n)
		}
	})
	t.Run("none_on_foot", func(t *testing.T) {
		n := 0
		for _, e := range AllEngineers() {
			if !e.OnFoot {
				continue
			}
			n++
			if e.HowRankRaised != "" {
				t.Errorf("%s works on foot and has %q", e.Name, e.HowRankRaised)
			}
		}
		if n != 13 {
			t.Errorf("%d engineers on foot, want 13", n)
		}
	})
	t.Run("no_amounts", func(t *testing.T) {
		for _, e := range AllEngineers() {
			if strings.ContainsFunc(e.HowRankRaised, unicode.IsDigit) {
				t.Errorf("%s: %q holds a digit", e.Name, e.HowRankRaised)
			}
		}
	})
	t.Run("the_activities_of_each", func(t *testing.T) {
		const workshop = "Engineering modules at the workshop"
		want := map[string]string{}
		for activities, names := range map[string][]string{
			", and selling commodities at the base.": {
				"Bill Turner", "Didi Vatermann", "Hera Tani", "Lei Cheung", "Liz Ryder",
				"Marco Qwent", "The Dweller", "Tiana Fortune", "Zacariah Nemo",
			},
			", and selling exploration data at the base.": {
				"Chloe Sedesi", "Elvira Martuuk", "Felicity Farseer", "Lori Jameson",
				"Professor Palin", "Ram Tah",
			},
			", and selling commodities or exploration data at the base.":                {"Selene Jean"},
			", and handing in bounty vouchers at the base.":                             {"Broo Tarquin", "Colonel Bris Dekker"},
			", and handing in bounty vouchers or combat bonds at the base.":             {"Juri Ishmaak"},
			", and selling exploration data or handing in bounty vouchers at the base.": {"The Sarge"},
			", and handing in Alliance bounty vouchers at the base.":                    {"Tod 'The Blaster' McQuinn"},
			"; the source names nothing else.": {
				"Etienne Dorn", "Marsha Hicks", "Mel Brandon", "Petra Olmanova",
			},
		} {
			for _, name := range names {
				want[name] = workshop + activities
			}
		}
		for _, e := range AllEngineers() {
			if e.OnFoot {
				continue
			}
			if e.HowRankRaised != want[e.Name] {
				t.Errorf("%s: %q, want %q", e.Name, e.HowRankRaised, want[e.Name])
			}
			delete(want, e.Name)
		}
		for name := range want {
			t.Errorf("%s is no ship engineer of the table", name)
		}
	})
}

// TestUnsureEngineerRowsAreMarked checks that the one row in doubt, Bill
// Turner's referral, is marked with its reason, and that no other row is.
func TestUnsureEngineerRowsAreMarked(t *testing.T) {
	var unsure []EngineerID
	for _, e := range AllEngineers() {
		if e.Unsure != "" {
			unsure = append(unsure, e.ID)
		}
	}
	if !slices.Equal(unsure, []EngineerID{idBillTurner}) {
		t.Errorf("rows marked unsure: %v, want Bill Turner's alone", unsure)
	}
	e, _ := EngineerByID(idBillTurner)
	if !strings.Contains(e.Unsure, "Selene Jean") || !strings.Contains(e.Unsure, "EliteDangerousCore") {
		t.Errorf("Bill Turner's reason %q does not name the referral in dispute and its sources", e.Unsure)
	}
	if !strings.Contains(e.HowFound, "Selene Jean") {
		t.Errorf("Bill Turner's HowFound %q does not follow the wiki", e.HowFound)
	}
}

// TestEngineerFactsOfAugust2024 checks that the four rows Frontier's notes of
// August 2024 changed hold the new figures, not the old.
func TestEngineerFactsOfAugust2024(t *testing.T) {
	for _, tc := range []struct {
		name      string
		id        EngineerID
		text      func(Engineer) string
		want, old string
	}{
		{"hero_ferrari", idHeroFerrari, func(e Engineer) string { return e.HowUnlocked }, "5 Settlement Defence Plans", "15 Settlement"},
		{"yarden_bond", idYardenBond, func(e Engineer) string { return e.HowInvited }, "5 Smear Campaign Plans", "8 Smear"},
		{"wellington_beck", idWellingtonBeck, func(e Engineer) string { return e.HowInvited }, "15 entertainment items", "25"},
		{"kit_fowler", idKitFowler, func(e Engineer) string { return e.HowInvited }, "5 Opinion Polls", "10 Opinion"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e, ok := EngineerByID(tc.id)
			if !ok {
				t.Fatalf("engineer %d is not in the table", tc.id)
			}
			text := tc.text(e)
			if !strings.Contains(text, tc.want) || strings.Contains(text, tc.old) {
				t.Errorf("%s: %q, want %q and not %q", e.Name, text, tc.want, tc.old)
			}
		})
	}
}

// TestEngineerByID checks the lookup by the id the journal gives.
func TestEngineerByID(t *testing.T) {
	t.Run("ship_engineer", func(t *testing.T) {
		e, ok := EngineerByID(idFelicityFarseer)
		if !ok || e.Name != "Felicity Farseer" || e.System != "Deciat" || e.Base != "Farseer Inc" || e.OnFoot {
			t.Errorf("EngineerByID(%d) = %+v, %v, want Felicity Farseer of Deciat, a ship engineer", idFelicityFarseer, e, ok)
		}
	})
	t.Run("on_foot_engineer", func(t *testing.T) {
		e, ok := EngineerByID(idDominoGreen)
		if !ok || e.Name != "Domino Green" || e.System != "Orishis" || !e.OnFoot {
			t.Errorf("EngineerByID(%d) = %+v, %v, want Domino Green of Orishis, on foot", idDominoGreen, e, ok)
		}
	})
	t.Run("unknown", func(t *testing.T) {
		if e, ok := EngineerByID(999999); ok || e != (Engineer{}) {
			t.Errorf("EngineerByID(999999) = %+v, %v, want nothing", e, ok)
		}
	})
}

// TestFindEngineer checks the loose lookup of a typed name.
func TestFindEngineer(t *testing.T) {
	t.Run("exact", func(t *testing.T) {
		for name, want := range map[string]EngineerID{
			"Felicity Farseer":          idFelicityFarseer,
			"The Dweller":               idTheDweller,
			"Tod 'The Blaster' McQuinn": idTodMcQuinn,
		} {
			if e, ok, _ := FindEngineer(name); !ok || e.ID != want {
				t.Errorf("FindEngineer(%q) = %d, %v, want %d", name, e.ID, ok, want)
			}
		}
	})
	t.Run("loose", func(t *testing.T) {
		for typed, want := range map[string]EngineerID{
			"felicity-farseer": idFelicityFarseer,
			"THE DWELLER":      idTheDweller,
			"ram tah":          idRamTah,
		} {
			if e, ok, _ := FindEngineer(typed); !ok || e.ID != want {
				t.Errorf("FindEngineer(%q) = %d, %v, want %d", typed, e.ID, ok, want)
			}
		}
	})
	t.Run("nickname_left_out", func(t *testing.T) {
		for _, typed := range []string{"Tod McQuinn", "tod mcquinn", `Tod "The Blaster" McQuinn`} {
			if e, ok, _ := FindEngineer(typed); !ok || e.ID != idTodMcQuinn {
				t.Errorf("FindEngineer(%q) = %d, %v, want %d", typed, e.ID, ok, idTodMcQuinn)
			}
		}
	})
	t.Run("unknown_gets_suggestions", func(t *testing.T) {
		e, ok, sugg := FindEngineer("Felicty Farseer")
		if ok || e != (Engineer{}) {
			t.Errorf("FindEngineer(Felicty Farseer) = %+v, %v, want no match", e, ok)
		}
		if !slices.Contains(sugg, "Felicity Farseer") {
			t.Errorf("FindEngineer(Felicty Farseer) suggests %q, want Felicity Farseer among them", sugg)
		}
	})
}

// TestEngineerOffers checks who works on what, by engineer and by module
// group.
func TestEngineerOffers(t *testing.T) {
	t.Run("by_engineer", func(t *testing.T) {
		offers := OffersOf(idFelicityFarseer)
		got := map[ModuleGroup]int{}
		for _, o := range offers {
			if o.EngineerID != idFelicityFarseer {
				t.Errorf("OffersOf(%d) holds an offer of %d", idFelicityFarseer, o.EngineerID)
			}
			got[o.Group] = o.MaxGrade
		}
		if got["frame_shift_drive"] != 5 || got["thrusters"] != 3 || got["power_plant"] != 1 {
			t.Errorf("Felicity Farseer's offers %v, want frame shift drive 5, thrusters 3 and power plant 1 among them", got)
		}
		order := map[ModuleGroup]int{}
		for i, g := range ModuleGroups() {
			order[g] = i
		}
		if !slices.IsSortedFunc(offers, func(a, b EngineerOffer) int { return order[a.Group] - order[b.Group] }) {
			t.Error("OffersOf is not in the order of ModuleGroups")
		}
		if _, ok := got["pulse_laser"]; ok {
			t.Error("Felicity Farseer offers pulse lasers")
		}
	})
	t.Run("by_module_group_highest_grade_first", func(t *testing.T) {
		offers := OffersFor("frame_shift_drive")
		if len(offers) < 2 {
			t.Fatalf("%d offers for frame shift drives, want several", len(offers))
		}
		if !slices.IsSortedFunc(offers, func(a, b EngineerOffer) int { return b.MaxGrade - a.MaxGrade }) {
			t.Errorf("offers %v are not the highest grade first", offers)
		}
		if offers[0].MaxGrade != 5 {
			t.Errorf("the first offer is grade %d, want 5", offers[0].MaxGrade)
		}
		if !slices.ContainsFunc(offers, func(o EngineerOffer) bool { return o.EngineerID == idFelicityFarseer && o.MaxGrade == 5 }) {
			t.Error("Felicity Farseer's grade 5 is not among the offers for frame shift drives")
		}
		for _, o := range offers {
			if o.Group != "frame_shift_drive" {
				t.Errorf("an offer for %s is among those for frame shift drives", o.Group)
			}
		}
		if got := OffersFor("cargo_hatch"); len(got) != 0 {
			t.Errorf("OffersFor(cargo_hatch) = %v, want none", got)
		}
	})
	t.Run("on_foot_engineer_has_none", func(t *testing.T) {
		for _, e := range AllEngineers() {
			if e.OnFoot && len(OffersOf(e.ID)) != 0 {
				t.Errorf("%s works on foot and has offers", e.Name)
			}
		}
		if got := OffersOf(idDominoGreen); len(got) != 0 {
			t.Errorf("OffersOf(Domino Green) = %v, want none", got)
		}
	})
	t.Run("pair_in_doubt_is_marked", func(t *testing.T) {
		var lifeSupport EngineerOffer
		for _, o := range OffersOf(idLoriJameson) {
			if o.Group == "life_support" {
				lifeSupport = o
			}
		}
		if lifeSupport.MaxGrade != 4 || !strings.Contains(lifeSupport.Unsure, "EDEngineer") {
			t.Errorf("Lori Jameson's life support offer %+v, want grade 4 with the sources' dispute as its reason", lifeSupport)
		}
		for _, o := range OffersOf(idFelicityFarseer) {
			if o.Group == "frame_shift_drive" && o.Unsure != "" {
				t.Errorf("Felicity Farseer's frame shift drive offer is marked unsure: %q", o.Unsure)
			}
		}
	})
}

// TestOfferKey checks the key of a pair, which the manifest's accepted
// differences use.
func TestOfferKey(t *testing.T) {
	if got := OfferKey(idFelicityFarseer, "frame_shift_drive"); got != "300100/frame_shift_drive" {
		t.Errorf("OfferKey = %q, want 300100/frame_shift_drive", got)
	}
	man, err := readManifest(dataFiles)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range man.Tables["engineer_offers"].AcceptedDifferences {
		id, group, ok := strings.Cut(a.Code, keySeparator)
		n, err := parseEngineerID(id)
		if !ok || err != nil || !ModuleGroup(group).Valid() {
			t.Errorf("accepted difference %q is not a pair of an engineer id and a module group", a.Code)
			continue
		}
		if _, known := EngineerByID(n); !known {
			t.Errorf("accepted difference %q names an engineer the table does not know", a.Code)
		}
	}
}
