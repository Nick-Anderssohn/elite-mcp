package commander

// The event of the Statistics line, which the game writes at each login: its
// own lifetime statistics of the player, an object for each section, such as
// Exploration, that holds numbers. Frontier's journal manual lists sections
// and figures, and each update can add to them or drop some, so nothing here
// names one: the event holds what the line held, under the game's own names.

// The bounds of a name and of a figure of a Statistics line. What is past one
// is left out of the event and counted there.
const (
	// MaxStatisticsNameBytes is the most bytes of the name of a section or a
	// figure. The longest the game has been seen to write has 66.
	MaxStatisticsNameBytes = 80
	// MaxStatisticsFigure is the largest figure passed on, and its negative
	// the smallest: every whole number between them is one a float64 holds
	// as the game wrote it, and past them some are not.
	MaxStatisticsFigure = 1<<53 - 1
)

// StatisticsListed is a Statistics line. It requires its time alone, and
// gives one event whatever else the line holds.
type StatisticsListed struct {
	Stamp
	// Sections are the line's sections, in order of name, byte by byte: each
	// key of the line but its time and its event's name that holds an object
	// and whose name is neither blank nor past MaxStatisticsNameBytes.
	Sections []StatisticsSection
	// ValuesOutside is how many of the line's own keys are no section: those
	// that hold anything but an object, and those whose name is blank or too
	// long.
	ValuesOutside int
}

// StatisticsSection is one section of the statistics, under the game's own
// name.
type StatisticsSection struct {
	Name string
	// Figures are the section's figures, in order of name, byte by byte.
	// Empty for a section with none.
	Figures []StatisticsFigure
	// NotShown is how many values of the section Figures lacks: a value that
	// is no number, a number past MaxStatisticsFigure either way, and one
	// whose name is blank or too long. Only the count of them is kept. In a
	// StatisticsChoice it also counts the figures past MaxStatisticsFigures.
	NotShown int
}

// StatisticsFigure is one figure of a section: the game's own name, and the
// number the game wrote, never rounded, added to or turned into another.
type StatisticsFigure struct {
	Name  string
	Value float64
}
