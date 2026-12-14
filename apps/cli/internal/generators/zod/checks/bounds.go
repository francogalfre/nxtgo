package checks

import (
	"math"
	"strconv"
)

// bound adds a min, max or len check: the length of a string or slice, the value of a number.
func (plan *Plan) bound(parameter, kind string) bool {
	if plan.named {
		return false
	}

	switch plan.subject {
	case subjectString, subjectArray:
		count, err := strconv.Atoi(parameter)
		if err != nil || count < 0 {
			return false
		}

		plan.lengthCall(kind, strconv.Itoa(count), count)

		return true
	case subjectNumber:
		value, err := strconv.ParseFloat(parameter, 64)
		if err != nil || math.IsInf(value, 0) || math.IsNaN(value) {
			return false
		}

		plan.valueCall(kind, strconv.FormatFloat(value, 'g', -1, 64))
		plan.lowerBound = plan.lowerBound || (kind != "max" && value > 0)

		return true
	case subjectBoolean, subjectOther:
	}

	return false
}

func (plan *Plan) lengthCall(kind, text string, count int) {
	if kind != "max" && count >= 1 {
		plan.lowerBound = true
	}

	switch kind {
	case "min":
		plan.Calls = append(plan.Calls, ".min("+text+")")
	case "max":
		plan.Calls = append(plan.Calls, ".max("+text+")")
	case "len":
		plan.Calls = append(plan.Calls, ".length("+text+")")
	}
}

func (plan *Plan) valueCall(kind, text string) {
	if kind != "max" {
		plan.Calls = append(plan.Calls, ".min("+text+")")
	}

	if kind != "min" {
		plan.Calls = append(plan.Calls, ".max("+text+")")
	}
}
