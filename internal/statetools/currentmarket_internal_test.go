package statetools

// CurrentMarketSentences are the two constants of current_market that state
// what is and is not known of the game's MeanPrice and IllegalElsewhere, by
// name, for TestCurrentMarketTexts of the external tests, which holds each
// word for word and in the description once. Defined in a test file, it is
// no part of the package.
var CurrentMarketSentences = map[string]string{
	"meanPriceSentence":        meanPriceSentence,
	"illegalElsewhereSentence": illegalElsewhereSentence,
}
