package journaltest

import "time"

// The builders of the voucher lines: the bounty in its two shapes, the two
// combat bonds, and the redemption in its two shapes. They follow the rules
// of the builders in lines.go: the game's key names in the game's order, a
// zero value means the made-up default, Omit leaves keys out, and the Unread
// keys come last. Each also writes keys of the game's own that the reader
// does not read, among them those that can name a pilot: a bounty's Target
// and PilotName. Every amount is made up; the factions are well-known public
// ones.

// The made-up defaults of the voucher lines.
const (
	DefaultVoucherFaction = "Mother Gaia"
	DefaultVictimFaction  = "Made Up Pirates"
	DefaultBountyReward   = 10000
	DefaultBondReward     = 20000
	// DefaultBountyTarget and DefaultPilotName are what a bounty names its
	// target: a ship's type and a made-up pilot, which the reader never
	// reads.
	DefaultBountyTarget = "viper"
	DefaultPilotName    = "Made Up Pilot"
)

// The keys of Every for the two shapes of the bounty and of the redemption.
const (
	EveryBountyRewards    = "Bounty" + formSeparator + "rewards"
	EveryBountyFaction    = "Bounty" + formSeparator + "faction"
	EveryRedeemFactions   = "RedeemVoucher" + formSeparator + "factions"
	EveryRedeemOneFaction = "RedeemVoucher" + formSeparator + "faction"
)

// BountyReward is one faction's reward on a Bounty line.
type BountyReward struct {
	Faction string // written as given
	Reward  int64  // written as given
	Omit    []string
}

// Bounty is the line the game writes when the player is awarded a bounty for
// a ship: a reward from each faction that wanted the target, in its Rewards
// list. Target and PilotName name who was killed; the reader reads neither.
type Bounty struct {
	At            time.Time
	Rewards       []BountyReward // nil means one reward of DefaultBountyReward from DefaultVoucherFaction
	Target        string         // "" means DefaultBountyTarget
	PilotName     string         // "" means DefaultPilotName
	VictimFaction string         // "" means DefaultVictimFaction
	Omit          []string
}

// Line returns the line.
func (b Bounty) Line() string {
	rewards := b.Rewards
	if rewards == nil {
		rewards = []BountyReward{{Faction: DefaultVoucherFaction, Reward: DefaultBountyReward}}
	}
	items := make([]string, len(rewards))
	var total int64
	for i, r := range rewards {
		items[i] = object(r.Omit, KeyValue{"Faction", r.Faction}, KeyValue{"Reward", r.Reward})
		total += r.Reward
	}
	pilot := or(b.PilotName, DefaultPilotName)
	return build(b.At, "Bounty", b.Omit,
		KeyValue{"Rewards", list(items)},
		KeyValue{"PilotName", "$npc_name_decorate:#name=" + pilot + ";"},
		KeyValue{"PilotName_Localised", pilot},
		KeyValue{"Target", or(b.Target, DefaultBountyTarget)},
		KeyValue{"TotalReward", total},
		KeyValue{"VictimFaction", or(b.VictimFaction, DefaultVictimFaction)},
	)
}

// FactionBounty is the other shape of the Bounty line, which the game writes
// for a target that is not a ship, such as a skimmer: one faction and its
// reward, with no Rewards list. Target names what was killed; the reader
// never reads it.
type FactionBounty struct {
	At            time.Time
	Faction       string // "" means DefaultVoucherFaction
	Reward        int64  // 0 means DefaultBountyReward
	Target        string // "" means "Skimmer"
	VictimFaction string // "" means DefaultVictimFaction
	Omit          []string
}

// Line returns the line.
func (b FactionBounty) Line() string {
	return build(b.At, "Bounty", b.Omit,
		KeyValue{"Target", or(b.Target, "Skimmer")},
		KeyValue{"Faction", or(b.Faction, DefaultVoucherFaction)},
		KeyValue{"Reward", or(b.Reward, DefaultBountyReward)},
		KeyValue{"VictimFaction", or(b.VictimFaction, DefaultVictimFaction)},
	)
}

// FactionKillBond is the line the game writes when the player is awarded a
// combat bond in a conflict zone.
type FactionKillBond struct {
	At              time.Time
	AwardingFaction string // "" means DefaultVoucherFaction
	Reward          int64  // 0 means DefaultBondReward
	VictimFaction   string // "" means DefaultVictimFaction
	Omit            []string
}

// Line returns the line.
func (b FactionKillBond) Line() string {
	return build(b.At, "FactionKillBond", b.Omit, bondKeys(b.AwardingFaction, b.Reward, b.VictimFaction)...)
}

// CapShipBond is the line the game writes when the player is awarded a
// combat bond for a capital ship.
type CapShipBond struct {
	At              time.Time
	AwardingFaction string // "" means DefaultVoucherFaction
	Reward          int64  // 0 means DefaultBondReward
	VictimFaction   string // "" means DefaultVictimFaction
	Omit            []string
}

// Line returns the line.
func (b CapShipBond) Line() string {
	return build(b.At, "CapShipBond", b.Omit, bondKeys(b.AwardingFaction, b.Reward, b.VictimFaction)...)
}

// bondKeys are the keys of a FactionKillBond or CapShipBond line.
func bondKeys(awarding string, reward int64, victim string) []KeyValue {
	return []KeyValue{
		{"Reward", or(reward, DefaultBondReward)},
		{"AwardingFaction", or(awarding, DefaultVoucherFaction)},
		{"VictimFaction", or(victim, DefaultVictimFaction)},
	}
}

// RedeemedFaction is one faction's part of a RedeemVoucher line's Factions
// list.
type RedeemedFaction struct {
	Faction string // written as given
	Amount  int64  // written as given
	Omit    []string
}

// RedeemVoucher is the line the game writes when the player cashes in
// vouchers. With Factions, it is the shape the game writes for bounties: a
// list of what each faction paid. Without, it is the shape it writes for
// combat bonds: one Faction with the total. BrokerPercentage is written only
// when given, as the game does for a redemption through a broker.
type RedeemVoucher struct {
	At               time.Time
	Type             string // "" means "bounty" with Factions, "CombatBond" without
	Amount           int64  // 0 means the sum of Factions, or DefaultBondReward without them
	Factions         []RedeemedFaction
	Faction          string // "" means DefaultVoucherFaction; written only without Factions
	BrokerPercentage float64
	Omit             []string
}

// Line returns the line.
func (r RedeemVoucher) Line() string {
	kind, amount := r.Type, r.Amount
	fields := []KeyValue{{"Type", ""}, {"Amount", int64(0)}}
	if r.Factions != nil {
		kind = or(kind, "bounty")
		items := make([]string, len(r.Factions))
		var sum int64
		for i, f := range r.Factions {
			items[i] = object(f.Omit, KeyValue{"Faction", f.Faction}, KeyValue{"Amount", f.Amount})
			sum += f.Amount
		}
		amount = or(amount, sum)
		fields = append(fields, KeyValue{"Factions", list(items)})
	} else {
		kind = or(kind, "CombatBond")
		amount = or(amount, DefaultBondReward)
		fields = append(fields, KeyValue{"Faction", or(r.Faction, DefaultVoucherFaction)})
	}
	fields[0].Value, fields[1].Value = kind, amount
	if r.BrokerPercentage != 0 {
		fields = append(fields, KeyValue{"BrokerPercentage", r.BrokerPercentage})
	}
	return build(r.At, "RedeemVoucher", r.Omit, fields...)
}

// everyBounty and everyRedemption are the lines of two shapes Every writes:
// a bounty of two factions, and a redemption of two factions through a
// broker.
var (
	everyBounty     = []BountyReward{{Faction: DefaultVoucherFaction, Reward: 10000}, {Faction: "Sol Workers' Party", Reward: 5000}}
	everyRedemption = []RedeemedFaction{{Faction: DefaultVoucherFaction, Amount: 7500}, {Faction: "Sol Workers' Party", Amount: 3750}}
)
