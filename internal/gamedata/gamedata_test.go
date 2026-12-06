package gamedata

import (
	"strings"
	"testing"
)

// TestNormalize checks each form in which the journal writes a symbol.
func TestNormalize(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   map[string]string
	}{
		{"lower_case", map[string]string{
			"SideWinder":                  "sidewinder",
			"Int_PowerPlant_Size2_Class1": "int_powerplant_size2_class1",
			"FLIGHTSUIT":                  "flightsuit",
		}},
		{"dollar_and_name_suffix", map[string]string{
			"$int_powerplant_size2_class1_name;": "int_powerplant_size2_class1",
			"$Flightsuit_Name;":                  "flightsuit",
			"$SAP8CoreContainer_Name;":           "sap8corecontainer",
		}},
		{"dollar_and_semicolon", map[string]string{
			"$hpt_pulselaser_fixed_small;": "hpt_pulselaser_fixed_small",
			"$Encrypted;":                  "encrypted",
			";":                            "",
			"$":                            "",
		}},
		{"already_normal", map[string]string{
			"sidewinder":                  "sidewinder",
			"int_powerplant_size2_class1": "int_powerplant_size2_class1",
			"cobramkiii":                  "cobramkiii",
			"":                            "",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for in, want := range tc.in {
				if got := Normalize(in); got != want {
					t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
				}
			}
		})
	}
}

// TestVesselKindOf checks the vessel rule against the codes the game writes
// for each kind, in the forms it writes them.
func TestVesselKindOf(t *testing.T) {
	for _, tc := range []struct {
		name  string
		want  VesselKind
		codes []string
	}{
		{"ship", VesselShip, []string{
			"SideWinder", "sidewinder", "CobraMkIII", "Asp", "Python", "Anaconda",
			"Federation_Corvette", "Empire_Trader", "Krait_MkII", "Type9_Military",
			"Mandalay", "$python_nx_name;",
		}},
		{"suit", VesselSuit, []string{
			"FlightSuit", "flightsuit", "UtilitySuit_Class1", "TacticalSuit_Class1",
			"ExplorationSuit_Class3", "$UtilitySuit_Class1_Name;",
		}},
		{"srv", VesselSRV, []string{
			"testbuggy", "TestBuggy", "combat_multicrew_srv_01", "Combat_Multicrew_SRV_01",
		}},
		{"taxi", VesselTaxi, []string{
			"adder_taxi", "Adder_Taxi", "viper_taxi",
		}},
		{"fighter", VesselFighter, []string{
			"independant_fighter", "Empire_Fighter", "federation_fighter", "GDN_Hybrid_Fighter_V1",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, code := range tc.codes {
				if got := VesselKindOf(code); got != tc.want {
					t.Errorf("VesselKindOf(%q) = %v, want %v", code, got, tc.want)
				}
			}
			if got := tc.want.String(); got == "" || strings.HasPrefix(got, "unknown") {
				t.Errorf("%d.String() = %q, want the kind's name", tc.want, got)
			}
		})
	}
	if got := VesselKind(99).String(); !strings.HasPrefix(got, "unknown") {
		t.Errorf("an unknown kind's String() = %q, want it to say it is unknown", got)
	}
}

// FuzzNormalize checks that the normal form is one: normalizing it again
// changes nothing, it is lower case, it keeps no part of the wrapper at its
// ends, and it is a part of the lower-cased symbol, never anything added.
func FuzzNormalize(f *testing.F) {
	for _, seed := range []string{
		"", "$", ";", "_name;", "$_name;", "$$x_name;_name;", "x;;", "$X_NAME;",
		"$int_powerplant_size2_class1_name;", "SideWinder", "Flightsuit",
		"\xff$abc;", "İstanbul", "ǅ", "ΣΑΣ_Name;",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, s string) {
		n := Normalize(s)
		if again := Normalize(n); again != n {
			t.Fatalf("Normalize(%q) = %q, and normalizing that gives %q", s, n, again)
		}
		if n != strings.ToLower(n) {
			t.Fatalf("Normalize(%q) = %q, which is not lower case", s, n)
		}
		if strings.HasPrefix(n, "$") || strings.HasSuffix(n, ";") {
			t.Fatalf("Normalize(%q) = %q, which keeps part of the wrapper", s, n)
		}
		if !strings.Contains(strings.ToLower(s), n) {
			t.Fatalf("Normalize(%q) = %q, which is not a part of the lower-cased symbol", s, n)
		}
		_ = VesselKindOf(s)
	})
}
