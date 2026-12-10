package convert

import "slices"

type diamondBase struct{ X int }

type diamondLeft struct{ diamondBase }

type diamondRight struct{ diamondBase }

type diamond struct {
	diamondLeft
	diamondRight
}

type diamondWithTop struct {
	diamondLeft
	diamondRight
	X string
}

func moreRows() []row {
	return slices.Concat(diamondRows(), quotedRows(), unknownRows(), knownRows())
}

func diamondRows() []row {
	return []row{
		{name: "diamond embeds cancel", value: diamond{}},
		{name: "shallower field beats a diamond", value: diamondWithTop{diamondLeft: diamondLeft{diamondBase{1}}, X: "top"}},
	}
}
