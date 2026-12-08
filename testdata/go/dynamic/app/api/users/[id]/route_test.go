package route

import "testing"

type ignoredInTests struct {
	Value string `json:"value"`
}

func TestNothing(t *testing.T) {
	_ = ignoredInTests{}
}
