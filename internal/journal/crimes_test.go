package journal

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestDecodeCrimeLines checks that the six crime and payment lines decode to
// their events, each with its time alone: both forms of a crime line, both
// shapes of a payment, a list read entry by entry, and a key of the wrong
// type not given.
func TestDecodeCrimeLines(t *testing.T) {
	at := clock(2026, 12, 1, 18, 0)
	stamp := commander.Stamp{At: at}
	str := commander.Some[string]
	cr := commander.Some[int64]
	yes, no := commander.Some(true), commander.Some(false)
	list := func(entries ...commander.Jurisdiction) commander.Opt[[]commander.Jurisdiction] {
		if entries == nil {
			entries = []commander.Jurisdiction{}
		}
		return commander.Some(entries)
	}
	const syndicate, cartel = "Made Up Syndicate", "Made Up Cartel"

	// check decodes a line that must give exactly want.
	check := func(t *testing.T, line string, want commander.Event) {
		t.Helper()
		got := decodeOne(t, line)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("decoded\n%+v\nwant\n%+v\nfrom %s", got, want, line)
		}
	}
	// raw writes a line of the event with its time and the keys given, as
	// JSON already written.
	raw := func(event, keys string) string {
		line := `{ "timestamp":"2026-12-01T18:00:00Z", "event":"` + event + `"`
		if keys != "" {
			line += ", " + keys
		}
		return line + " }"
	}
	commit := func(c commander.CrimeCommitted) commander.CrimeCommitted { c.Stamp = stamp; return c }
	paid := func(p commander.CrimePaid) commander.CrimePaid { p.Stamp = stamp; return p }
	recorded := func(which commander.CrimeLine, j commander.Opt[[]commander.Jurisdiction]) commander.CrimeRecorded {
		return commander.CrimeRecorded{Stamp: stamp, Line: which, Jurisdictions: j}
	}

	t.Run("commit_crime_fine", func(t *testing.T) {
		check(t, journaltest.CommitCrime{At: at, Faction: "Mother Gaia", Fine: 500}.Line(),
			commit(commander.CrimeCommitted{Faction: str("Mother Gaia"), Fine: cr(500)}))
	})
	t.Run("commit_crime_bounty", func(t *testing.T) {
		check(t, journaltest.CommitCrime{At: at, Bounty: 2000}.Line(),
			commit(commander.CrimeCommitted{Faction: str(journaltest.DefaultCrimeFaction), Bounty: cr(2000)}))
	})
	t.Run("commit_crime_with_both", func(t *testing.T) {
		check(t, journaltest.CommitCrime{At: at, Fine: 100, Bounty: 2000}.Line(),
			commit(commander.CrimeCommitted{Faction: str(journaltest.DefaultCrimeFaction), Fine: cr(100), Bounty: cr(2000)}))
	})
	t.Run("commit_crime_of_the_new_form", func(t *testing.T) {
		check(t, journaltest.CommitCrime{At: at, Jurisdictions: []journaltest.Jurisdiction{
			{Name: syndicate, Fine: 0, Bounty: 1000, Confirmed: false, Hostile: true},
			{Type: "Power", Fine: 0, Bounty: 500, Confirmed: true, Hostile: false},
		}}.Line(), commit(commander.CrimeCommitted{Jurisdictions: list(
			commander.Jurisdiction{Type: str("Faction"), Name: str(syndicate), Fine: cr(0), Bounty: cr(1000), Confirmed: no},
			commander.Jurisdiction{Type: str("Power"), Name: str(journaltest.DefaultPower), Fine: cr(0), Bounty: cr(500), Confirmed: yes},
		)}))
	})
	t.Run("commit_crime_of_both_forms", func(t *testing.T) {
		check(t, journaltest.CommitCrime{At: at, Faction: "Mother Gaia", Bounty: 300, Jurisdictions: []journaltest.Jurisdiction{
			{Name: cartel, Fine: 300, Bounty: 0, Confirmed: true},
		}}.Line(), commit(commander.CrimeCommitted{Faction: str("Mother Gaia"), Bounty: cr(300), Jurisdictions: list(
			commander.Jurisdiction{Type: str("Faction"), Name: str(cartel), Fine: cr(300), Bounty: cr(0), Confirmed: yes},
		)}))
	})
	t.Run("commit_crime_with_its_time_alone", func(t *testing.T) {
		check(t, raw("CommitCrime", ""), commit(commander.CrimeCommitted{}))
		build := journaltest.Every()[journaltest.EveryCommitCrimeFine]
		check(t, build("CrimeType", "Faction", "Victim", "Victim_Localised", "Fine", "Unread_Text", "Unread_Nested"),
			commander.CrimeCommitted{Stamp: commander.Stamp{At: journaltest.DefaultTime}})
	})

	t.Run("pay_fines_of_one_faction", func(t *testing.T) {
		check(t, journaltest.PayFines{At: at, Faction: "Mother Gaia"}.Line(),
			paid(commander.CrimePaid{Kind: commander.CrimeFine, AllFines: no, Faction: str("Mother Gaia")}))
	})
	t.Run("pay_fines_of_all", func(t *testing.T) {
		check(t, journaltest.PayFines{At: at, AllFines: true, BrokerPercentage: 25.0}.Line(),
			paid(commander.CrimePaid{Kind: commander.CrimeFine, AllFines: yes}))
	})
	t.Run("pay_bounties_of_one_faction", func(t *testing.T) {
		check(t, journaltest.PayBounties{At: at, Faction: "Mother Gaia", FactionLocalised: "Made Up Display Text"}.Line(),
			paid(commander.CrimePaid{Kind: commander.CrimeBounty, AllFines: no, Faction: str("Mother Gaia")}))
	})
	t.Run("pay_bounties_of_all", func(t *testing.T) {
		check(t, journaltest.PayBounties{At: at, AllFines: true, BrokerPercentage: 25.0}.Line(),
			paid(commander.CrimePaid{Kind: commander.CrimeBounty, AllFines: yes}))
	})
	t.Run("a_payment_with_its_time_alone", func(t *testing.T) {
		check(t, raw("PayFines", ""), paid(commander.CrimePaid{Kind: commander.CrimeFine}))
		check(t, raw("PayBounties", ""), paid(commander.CrimePaid{Kind: commander.CrimeBounty}))
		check(t, journaltest.PayBounties{At: at, Omit: []string{"Amount", "AllFines", "ShipID", "Unread_Text", "Unread_Nested"}}.Line(),
			paid(commander.CrimePaid{Kind: commander.CrimeBounty}))
	})

	t.Run("crime_confirm", func(t *testing.T) {
		check(t, journaltest.CrimeConfirm{At: at, Jurisdictions: []journaltest.Jurisdiction{
			{Name: syndicate, ConfirmedBounty: 1000, ConfirmedFine: 0},
			{Type: "Power", ConfirmedBounty: 0, ConfirmedFine: 250},
		}}.Line(), recorded(commander.CrimeConfirmLine, list(
			commander.Jurisdiction{Type: str("Faction"), Name: str(syndicate), ConfirmedBounty: cr(1000), ConfirmedFine: cr(0)},
			commander.Jurisdiction{Type: str("Power"), Name: str(journaltest.DefaultPower), ConfirmedBounty: cr(0), ConfirmedFine: cr(250)},
		)))
	})
	t.Run("crime_bounty_payoff", func(t *testing.T) {
		check(t, journaltest.CrimeBountyPayoff{At: at, WasGlobalPayoff: 1, MaxTierPaidOff: 3, Jurisdictions: []journaltest.Jurisdiction{
			{Name: syndicate, CrimeTier: 2, Bounty: 1000, Fine: 0},
		}}.Line(), recorded(commander.CrimeBountyPayoffLine, list(
			commander.Jurisdiction{Type: str("Faction"), Name: str(syndicate), Fine: cr(0), Bounty: cr(1000)},
		)))
	})
	t.Run("surrender", func(t *testing.T) {
		check(t, journaltest.Surrender{At: at, Jurisdictions: []journaltest.Jurisdiction{{Name: cartel}, {Type: "Power"}}}.Line(),
			recorded(commander.SurrenderLine, list(
				commander.Jurisdiction{Type: str("Faction"), Name: str(cartel)},
				commander.Jurisdiction{Type: str("Power"), Name: str(journaltest.DefaultPower)},
			)))
	})
	t.Run("a_new_line_with_its_time_alone", func(t *testing.T) {
		for event, which := range map[string]commander.CrimeLine{
			"CrimeConfirm":      commander.CrimeConfirmLine,
			"CrimeBountyPayoff": commander.CrimeBountyPayoffLine,
			"Surrender":         commander.SurrenderLine,
		} {
			check(t, raw(event, ""), recorded(which, commander.Opt[[]commander.Jurisdiction]{}))
		}
		check(t, journaltest.CrimeBountyPayoff{At: at, Omit: []string{"WasGlobalPayoff", "MaxTierPaidOff", "Jurisdictions"}}.Line(),
			recorded(commander.CrimeBountyPayoffLine, commander.Opt[[]commander.Jurisdiction]{}))
	})

	t.Run("a_key_of_the_wrong_type_is_not_given", func(t *testing.T) {
		check(t, raw("CommitCrime", `"Faction":7, "Fine":"500", "Bounty":1.5, "Jurisdictions":{ "Type":"Faction" }`),
			commit(commander.CrimeCommitted{}))
		check(t, raw("CommitCrime", `"Faction":[ "Mother Gaia" ], "Fine":true, "Bounty":{}, "Jurisdictions":"none"`),
			commit(commander.CrimeCommitted{}))
		check(t, raw("CommitCrime", `"Faction":"Mother Gaia", "Fine":1e30, "Bounty":2000`),
			commit(commander.CrimeCommitted{Faction: str("Mother Gaia"), Bounty: cr(2000)}))
		check(t, raw("PayFines", `"AllFines":"yes", "Faction":{ "Name":"Mother Gaia" }`), paid(commander.CrimePaid{Kind: commander.CrimeFine}))
		check(t, raw("PayBounties", `"AllFines":1, "Faction":false`), paid(commander.CrimePaid{Kind: commander.CrimeBounty}))
		check(t, raw("Surrender", `"Jurisdictions":7`), recorded(commander.SurrenderLine, commander.Opt[[]commander.Jurisdiction]{}))
	})
	t.Run("an_entry_key_of_the_wrong_type_is_not_given", func(t *testing.T) {
		check(t, journaltest.CrimeConfirm{At: at, Jurisdictions: []journaltest.Jurisdiction{
			{Name: syndicate, Fine: "10", Bounty: 2.5, Confirmed: "true", ConfirmedFine: true, ConfirmedBounty: map[string]any{}},
			{Name: syndicate, Fine: -5, Bounty: int64(9007199254740993), Confirmed: false, ConfirmedFine: 1, ConfirmedBounty: []int{1}},
		}}.Line(), recorded(commander.CrimeConfirmLine, list(
			commander.Jurisdiction{Type: str("Faction"), Name: str(syndicate)},
			commander.Jurisdiction{Type: str("Faction"), Name: str(syndicate), Fine: cr(-5), Bounty: cr(9007199254740993),
				Confirmed: no, ConfirmedFine: cr(1)},
		)))
		check(t, raw("CommitCrime", `"Jurisdictions":[ { "Type":3, "Name":"`+syndicate+`", "Bounty":10 }, `+
			`{ "Type":"Faction", "Name":7, "Name_Localised":[] }, { "Type":"Faction", "Name":"`+syndicate+`", "Name_Localised":5 } ]`),
			commit(commander.CrimeCommitted{Jurisdictions: list(
				commander.Jurisdiction{Bounty: cr(10)},
				commander.Jurisdiction{Type: str("Faction")},
				commander.Jurisdiction{Type: str("Faction"), Name: str(syndicate)},
			)}))
	})
	t.Run("a_list_that_is_not_an_array_is_not_given", func(t *testing.T) {
		for _, value := range []string{`{}`, `"none"`, `3`, `true`, `null`, `{ "Type":"Faction", "Name":"` + syndicate + `" }`} {
			check(t, raw("CommitCrime", `"Jurisdictions":`+value), commit(commander.CrimeCommitted{}))
			check(t, raw("CrimeConfirm", `"Jurisdictions":`+value), recorded(commander.CrimeConfirmLine, commander.Opt[[]commander.Jurisdiction]{}))
		}
	})
	t.Run("an_entry_that_is_not_an_object_gives_nothing", func(t *testing.T) {
		check(t, raw("CrimeBountyPayoff", `"Jurisdictions":[ 1, "Faction", null, [ { "Type":"Faction" } ], true, { "Type":"Faction", "Name":"`+cartel+`" } ]`),
			recorded(commander.CrimeBountyPayoffLine, list(
				commander.Jurisdiction{}, commander.Jurisdiction{}, commander.Jurisdiction{}, commander.Jurisdiction{}, commander.Jurisdiction{},
				commander.Jurisdiction{Type: str("Faction"), Name: str(cartel)},
			)))
	})
	t.Run("an_empty_list_is_given", func(t *testing.T) {
		check(t, journaltest.CommitCrime{At: at, Jurisdictions: []journaltest.Jurisdiction{}}.Line(),
			commit(commander.CrimeCommitted{Jurisdictions: list()}))
		check(t, journaltest.Surrender{At: at, Jurisdictions: []journaltest.Jurisdiction{}}.Line(),
			recorded(commander.SurrenderLine, list()))
	})
	t.Run("a_key_the_reader_does_not_know_is_ignored", func(t *testing.T) {
		plain := raw("CommitCrime", `"Faction":"Mother Gaia", "Bounty":200, "Jurisdictions":[ { "Type":"Faction", "Name":"`+syndicate+`", "Fine":5 } ]`)
		extra := raw("CommitCrime", `"MadeUpKey":{ "Faction":"Another" }, "Faction":"Mother Gaia", "Bounty":200, "Tier":3, `+
			`"Jurisdictions":[ { "Type":"Faction", "MadeUpEntryKey":[ 1, 2 ], "Name":"`+syndicate+`", "Fine":5, "CrimeTier":4, `+
			`"Hostile":true, "FactionID":75, "PowerID":"x" } ], "CrimeType":"murder", "Victim":"Made Up", "Amount":3`)
		want := decodeOne(t, plain)
		if got := decodeOne(t, extra); !reflect.DeepEqual(got, want) {
			t.Errorf("with keys the reader does not know\n%+v\nwant\n%+v", got, want)
		}
		check(t, raw("PayFines", `"Amount":1250, "AllFines":true, "ShipID":4, "BrokerPercentage":25, "Faction_Localised":"Made Up", "MadeUpKey":null`),
			paid(commander.CrimePaid{Kind: commander.CrimeFine, AllFines: yes}))
		check(t, raw("CrimeBountyPayoff", `"WasGlobalPayoff":1, "MaxTierPaidOff":"high", "MadeUpKey":[]`),
			recorded(commander.CrimeBountyPayoffLine, commander.Opt[[]commander.Jurisdiction]{}))
	})
	t.Run("the_localised_name_comes_first", func(t *testing.T) {
		check(t, journaltest.Surrender{At: at, Jurisdictions: []journaltest.Jurisdiction{
			{Name: "$faction_Made Up Syndicate;", NameLocalised: "Made Up Display Text"},
			{Name: "$faction_Made Up Syndicate;", NameLocalised: journaltest.Empty},
			{Name: syndicate, NameLocalised: "   "},
			{Type: "Power", Name: journaltest.DefaultPower, NameLocalised: "Made Up Power Text"},
		}}.Line(), recorded(commander.SurrenderLine, list(
			commander.Jurisdiction{Type: str("Faction"), Name: str("Made Up Display Text")},
			commander.Jurisdiction{Type: str("Faction"), Name: str(syndicate)},
			commander.Jurisdiction{Type: str("Faction"), Name: str(syndicate)},
			commander.Jurisdiction{Type: str("Power"), Name: str("Made Up Power Text")},
		)))
	})
	t.Run("the_symbol_form_of_a_faction", func(t *testing.T) {
		const symbol = "$faction_Mother Gaia;"
		check(t, journaltest.CommitCrime{At: at, Faction: symbol, Fine: 500}.Line(),
			commit(commander.CrimeCommitted{Faction: str("Mother Gaia"), Fine: cr(500)}))
		check(t, journaltest.PayBounties{At: at, Faction: symbol, FactionLocalised: "Made Up Display Text"}.Line(),
			paid(commander.CrimePaid{Kind: commander.CrimeBounty, AllFines: no, Faction: str("Mother Gaia")}))
		check(t, journaltest.CrimeConfirm{At: at, Jurisdictions: []journaltest.Jurisdiction{{Name: "$faction_" + syndicate + ";"}}}.Line(),
			recorded(commander.CrimeConfirmLine, list(commander.Jurisdiction{Type: str("Faction"), Name: str(syndicate)})))
	})
	t.Run("a_name_that_is_empty_or_only_spaces_is_not_given", func(t *testing.T) {
		check(t, journaltest.CommitCrime{At: at, Faction: journaltest.Empty, Bounty: 100}.Line(), commit(commander.CrimeCommitted{Bounty: cr(100)}))
		check(t, journaltest.PayFines{At: at, Faction: "  "}.Line(), paid(commander.CrimePaid{Kind: commander.CrimeFine, AllFines: no}))
		check(t, journaltest.Surrender{At: at, Jurisdictions: []journaltest.Jurisdiction{
			{Name: journaltest.Empty}, {Type: journaltest.Empty, Name: syndicate}, {Type: " ", Name: syndicate},
		}}.Line(), recorded(commander.SurrenderLine, list(
			commander.Jurisdiction{Type: str("Faction")}, commander.Jurisdiction{}, commander.Jurisdiction{},
		)))
	})
	t.Run("the_type_is_compared_without_regard_to_case", func(t *testing.T) {
		check(t, journaltest.Surrender{At: at, Jurisdictions: []journaltest.Jurisdiction{
			{Type: "faction", Name: syndicate}, {Type: "POWER", Name: journaltest.OtherPower},
		}}.Line(), recorded(commander.SurrenderLine, list(
			commander.Jurisdiction{Type: str("faction"), Name: str(syndicate)},
			commander.Jurisdiction{Type: str("POWER"), Name: str(journaltest.OtherPower)},
		)))
	})
	t.Run("no_time_drops_the_line", func(t *testing.T) {
		for event, build := range journaltest.Every() {
			if !isCrimeLine(journaltest.EventOf(event)) {
				continue
			}
			for _, line := range []string{build("timestamp"), strings.Replace(build(), journaltest.DefaultTime.Format("2006-01-02T15:04:05Z"), "yesterday", 1)} {
				if events, known, ok := decodeLine([]byte(line)); !known || ok || events != nil {
					t.Errorf("%s: known=%v ok=%v and %d events, want the line dropped: %s", event, known, ok, len(events), line)
				}
			}
		}
	})
	t.Run("statistics_has_no_decoder", func(t *testing.T) {
		if _, ok := decoders["Statistics"]; ok {
			t.Fatalf("Statistics has a decoder")
		}
		line := raw("Statistics", `"Crime":{ "Notoriety":3, "Fines":1, "Total_Fines":500, "Bounties_Received":2 }`)
		if events, known, ok := decodeLine([]byte(line)); known || !ok || events != nil {
			t.Errorf("a Statistics line: known=%v ok=%v and %d events, want it skipped unread", known, ok, len(events))
		}
	})
}

// crimeLines are the six crime and payment lines the reader decodes.
var crimeLines = []string{"CommitCrime", "CrimeConfirm", "CrimeBountyPayoff", "Surrender", "PayFines", "PayBounties"}

// isCrimeLine reports whether an event's name is one of crimeLines.
func isCrimeLine(event string) bool { return slices.Contains(crimeLines, event) }

// TestEveryCrimeLineHasItsBuilders checks that Every writes each of the six
// lines, CommitCrime in its three forms, and that each of the new-form lines
// writes a Jurisdictions list.
func TestEveryCrimeLineHasItsBuilders(t *testing.T) {
	every := journaltest.Every()
	for _, key := range []string{
		journaltest.EveryCommitCrimeFine, journaltest.EveryCommitCrimeBounty, journaltest.EveryCommitCrimeJurisdictions,
		"CrimeConfirm", "CrimeBountyPayoff", "Surrender", "PayFines", "PayBounties",
	} {
		build, ok := every[key]
		if !ok {
			t.Errorf("Every has no builder for %s", key)
			continue
		}
		hasList := strings.Contains(build(), `"Jurisdictions":`)
		newForm := key != journaltest.EveryCommitCrimeFine && key != journaltest.EveryCommitCrimeBounty && !strings.HasPrefix(key, "Pay")
		if hasList != newForm {
			t.Errorf("%s writes a Jurisdictions list: %v, want %v", key, hasList, newForm)
		}
	}
	line := every[journaltest.EveryCommitCrimeJurisdictions]()
	for _, key := range []string{`"Faction":`, `"Fine":`, `"Bounty":`} {
		if strings.Contains(strings.SplitN(line, `"Jurisdictions":`, 2)[0], key) {
			t.Errorf("the new form's CommitCrime writes the old form's %s: %s", key, line)
		}
	}
}
