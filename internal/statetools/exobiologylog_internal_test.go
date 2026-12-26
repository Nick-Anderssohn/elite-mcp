package statetools

// ExobiologyLogSentences are the five constants of exobiology_log that state
// the game's rules or the server's own, by name, for TestExobiologyLogTexts of
// the external tests, which holds each word for word and in the description
// once. Defined in a test file, it is no part of the package.
var ExobiologyLogSentences = map[string]string{
	"samplingSentences": samplingSentences,
	"mappingSentence":   mappingSentence,
	"saleSentences":     saleSentences,
	"deathSentence":     deathSentence,
	"bonusSentence":     bonusSentence,
}

// ExobiologyLogRefusals are the refusals of exobiology_log's arguments, by
// name, for TestExobiologyLogArguments. Defined in a test file, they are no
// part of the package.
var ExobiologyLogRefusals = map[string]string{
	"bodiesAskedAlone": bodiesAskedAloneRefused,
	"blankBodyName":    blankBodyNameRefused,
	"longBodyName":     longBodyNameRefused,
}

// MaxNameRunes is the most characters a typed name that an answer echoes may
// have, for the arguments' tests. Defined in a test file, it is no part of
// the package.
const MaxNameRunes = maxNameRunes
