package statetools

// MercCoinFigureSentence is the one sentence of career_statistics that names
// a figure, for TestCareerStatisticsTexts of the external tests, which holds
// it word for word. Defined in a test file, it is no part of the package.
const MercCoinFigureSentence = mercCoinFigureSentence

// CareerStatisticsRefusals are the refusals of a name of sections, by name,
// for TestCareerStatisticsArguments. Defined in a test file, they are no part
// of the package.
var CareerStatisticsRefusals = map[string]string{
	"blankName": blankSectionNameRefused,
	"longName":  longSectionNameRefused,
}

// FactionReputationRefusals are the refusals of a name of factions, by name,
// for TestFactionReputationArguments. Defined in a test file, they are no part
// of the package.
var FactionReputationRefusals = map[string]string{
	"blankName": blankFactionNameRefused,
	"longName":  longFactionNameRefused,
}
