package gamedata

import "testing"

// checkPowerplayGoodRows checks what is particular to the Powerplay goods
// table: it holds the 42 commodities of EDDI's Powerplay category at the
// pinned commit, with the codes' own spellings, among them ones that look
// misspelt.
func checkPowerplayGoodRows(t *testing.T, rows []row) {
	if len(rows) != 42 {
		t.Errorf("the table has %d rows, want the 42 of EDDI's Powerplay category", len(rows))
	}
	have := map[string]bool{}
	for _, r := range rows {
		have[r.fields["code"]] = true
	}
	for _, code := range []string{"restrictedpackage", "alliancelegaslativecontracts", "lavignygarisonsupplies", "utopianpublicity"} {
		if !have[code] {
			t.Errorf("the table lacks %q", code)
		}
	}
}

func TestIsPowerplayGood(t *testing.T) {
	t.Run("on_the_list", func(t *testing.T) {
		for _, code := range []string{"restrictedpackage", "alliancelegaslativecontracts", "lavignygarisonsupplies"} {
			if !IsPowerplayGood(code) {
				t.Errorf("IsPowerplayGood(%q) = false, want true", code)
			}
		}
	})
	t.Run("in_any_form_the_journal_writes", func(t *testing.T) {
		for _, code := range []string{"RestrictedPackage", "$restrictedpackage_name;", "$RestrictedPackage;"} {
			if !IsPowerplayGood(code) {
				t.Errorf("IsPowerplayGood(%q) = false, want true", code)
			}
		}
	})
	t.Run("an_ordinary_commodity", func(t *testing.T) {
		for _, code := range []string{"gold", "lavianbrandy", "$tritium_name;", "restricted package"} {
			if IsPowerplayGood(code) {
				t.Errorf("IsPowerplayGood(%q) = true, want false", code)
			}
		}
	})
	t.Run("an_empty_code", func(t *testing.T) {
		for _, code := range []string{"", "$;", "  "} {
			if IsPowerplayGood(code) {
				t.Errorf("IsPowerplayGood(%q) = true, want false", code)
			}
		}
	})
}
