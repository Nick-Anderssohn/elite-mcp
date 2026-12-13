package commander

// The events of the market trade lines, contract 1 of the plan of cycle 40: a
// MarketBuy line, goods bought at a station's commodity market, and a
// MarketSell line, goods sold at one. Their keys are those Frontier's journal
// manual and the community's journal schemas (jixxed/ed-journal-schemas,
// commit 128c100) give.
//
// Each requires its time, the commodity's code, the count and the line's
// figures: a sum over trades of which one lacked a figure would be partial
// and read as whole. Every figure is the whole number the line holds, 64 bits
// wide, of any sign. The market and the display name are given only when the
// line gives them, and each of the three marks of a sale only when the line
// gives it as a JSON true or false: the owner's rule that a mark the line
// leaves out is false is applied once, where the trades are kept, and nowhere
// else.

// CommodityBought is a MarketBuy line: the player bought goods at a station's
// commodity market.
type CommodityBought struct {
	Stamp
	// Code is the line's Type, the game's code of the commodity, as the line
	// writes it: the state keeps it in the normal form of gamedata.Normalize.
	Code     string
	Name     Opt[string]   // Type_Localised: the commodity's display name, beside its code
	Count    int64         // Count: units, which are tons
	Price    int64         // BuyPrice: the price of one unit
	Total    int64         // TotalCost
	MarketID Opt[MarketID] // MarketID: the market traded at
}

// CommoditySold is a MarketSell line: the player sold goods at a station's
// commodity market.
type CommoditySold struct {
	Stamp
	// Code is the line's Type, the game's code of the commodity, as the line
	// writes it: the state keeps it in the normal form of gamedata.Normalize.
	Code     string
	Name     Opt[string]   // Type_Localised: the commodity's display name, beside its code
	Count    int64         // Count: units, which are tons
	Price    int64         // SellPrice: the price of one unit
	Total    int64         // TotalSale
	MarketID Opt[MarketID] // MarketID: the market traded at
	// AvgPricePaid is the game's average price paid for the goods sold: 0
	// for goods the player did not buy, such as goods stolen or collected.
	AvgPricePaid int64
	// The three marks of a sale, each as the line wrote it: the game writes
	// them only when they are true.
	BlackMarket Opt[bool] // BlackMarket: sold at a black market
	Stolen      Opt[bool] // StolenGoods: the goods were stolen
	Illegal     Opt[bool] // IllegalGoods: the goods are illegal there
}
