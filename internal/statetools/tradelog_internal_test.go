package statetools

// TradeLogRuleSentences are the three constants of trade_log that state the
// game's rules or the owner's, by name, for TestTradeLogTexts of the
// external tests, which holds each word for word and in the description
// once. Defined in a test file, it is no part of the package.
var TradeLogRuleSentences = map[string]string{
	"notBoughtSentence":       notBoughtSentence,
	"tradeMarksSentences":     tradeMarksSentences,
	"governmentWordsSentence": governmentWordsSentence,
}
