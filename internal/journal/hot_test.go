package journal

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestHotIsNotRead checks that no line's Hot changes what is decoded: each
// line that wrote the key before the game's update 4.5.0.0 decodes to the
// same events with Hot true, with Hot false and with the key left out. The
// update did away with hot modules, and its journal writes the key nowhere.
func TestHotIsNotRead(t *testing.T) {
	engineered := journaltest.StoredEngineering{Blueprint: "ShieldGenerator_Reinforced", Level: 3, Quality: 0.25}
	// hotState is how a line writes Hot: true, false or not at all.
	type hotState struct {
		hot  bool
		omit []string
	}
	states := map[string]hotState{
		"true":    {hot: true},
		"false":   {hot: false},
		"omitted": {omit: []string{"Hot"}},
	}
	for name, line := range map[string]func(hotState) string{
		"ModuleStore": func(s hotState) string {
			return journaltest.ModuleStore{Engineering: engineered, Hot: s.hot, ReplacementItem: "int_shieldgenerator_size2_class1", Omit: s.omit}.Line()
		},
		"MassModuleStore": func(s hotState) string {
			return journaltest.MassModuleStore{Items: []journaltest.StoredModule{
				{Slot: journaltest.DefaultFromSlot, Name: journaltest.DefaultWeapon, Engineering: engineered, Hot: s.hot, Omit: s.omit},
				{Slot: journaltest.DefaultToSlot, Name: journaltest.DefaultWeapon, Hot: s.hot, Omit: s.omit},
			}}.Line()
		},
		"ModuleRetrieve": func(s hotState) string {
			return journaltest.ModuleRetrieve{Engineering: engineered, Hot: s.hot, SwapOutItem: "int_shieldgenerator_size2_class1", Omit: s.omit}.Line()
		},
		"StoredShips": func(s hotState) string {
			return journaltest.StoredShips{
				ShipsHere: []journaltest.ListedShip{{ShipID: 5, ShipType: "asp", Value: 6000000, Hot: s.hot, Omit: s.omit}},
				ShipsRemote: []journaltest.ListedShip{
					{ShipID: 6, ShipType: "type6", Value: 1000000, Hot: s.hot, Omit: s.omit},
					{ShipID: 7, ShipType: "eagle", Value: 40000, InTransit: true, Hot: s.hot, Omit: s.omit},
				},
			}.Line()
		},
		"StoredModules": func(s hotState) string {
			return journaltest.StoredModules{Items: []journaltest.ListedModule{
				{Name: "int_shieldgenerator_size4_class5", StorageSlot: 1, Engineering: engineered, Hot: s.hot, Omit: s.omit},
				{Name: journaltest.DefaultWeapon, StorageSlot: 2, InTransit: true, Hot: s.hot, Omit: s.omit},
			}}.Line()
		},
	} {
		t.Run(name, func(t *testing.T) {
			want, known, ok := decodeLine([]byte(line(states["false"])))
			if !known || !ok || len(want) == 0 {
				t.Fatalf("Hot false: known=%v ok=%v events=%d, want a decoded line", known, ok, len(want))
			}
			for state, keys := range map[string]string{"true": `"Hot":true`, "false": `"Hot":false`, "omitted": ""} {
				l := line(states[state])
				// The line holds the key as the state says, so that the
				// comparison is of a line that writes it.
				if has := strings.Contains(l, `"Hot"`); has != (keys != "") || (keys != "" && !strings.Contains(l, keys)) {
					t.Fatalf("Hot %s: the line is %s, want it to hold %q", state, l, keys)
				}
				got, known, ok := decodeLine([]byte(l))
				if !known || !ok || !reflect.DeepEqual(got, want) {
					t.Errorf("Hot %s: known=%v ok=%v\n%+v\nwant\n%+v", state, known, ok, got, want)
				}
			}
		})
	}
}
