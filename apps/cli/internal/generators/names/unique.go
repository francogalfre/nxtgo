package names

import "strconv"

// Taken is the names already in use in one namespace.
type Taken map[string]bool

// Claim takes the name, adding a number from 2 on when it is already in use.
func (taken Taken) Claim(name string) string {
	claimed := name

	for counter := 2; taken[claimed]; counter++ {
		claimed = name + strconv.Itoa(counter)
	}

	taken[claimed] = true

	return claimed
}
