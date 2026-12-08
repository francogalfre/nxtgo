package handlers

var methodOrder = []string{"GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}

func methodRank(name string) int {
	for rank, method := range methodOrder {
		if method == name {
			return rank
		}
	}

	return -1
}
