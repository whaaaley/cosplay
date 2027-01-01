package contract

import (
	"encoding/json"
	"strconv"
	"strings"
)

// largest is the largest whole number that JavaScript holds exactly.
const largest = 9007199254740991

// size says what a piece of JSON is when it is read as a whole number.
type size int

const (
	notWhole size = iota
	tooLarge
	fits
)

// whole reads a number exactly, also one written as 0.0 or 1e2. A float would round it, and a huge exponent is never written out.
func (n node) whole() (int64, size) {
	number, ok := n.value.(json.Number)
	if !ok {
		return 0, notWhole
	}
	written, minus := strings.CutPrefix(strings.ToLower(number.String()), "-")
	written, power, _ := strings.Cut(written, "e")
	before, after, _ := strings.Cut(written, ".")
	all := strings.TrimLeft(before+after, "0")
	digits := strings.TrimRight(all, "0")
	if digits == "" {
		return 0, fits
	}
	// A power beyond 32 bits becomes the largest one, which is as much too large or too small.
	shift, _ := strconv.ParseInt(power, 10, 32)
	zeros := shift - int64(len(after)) + int64(len(all)-len(digits))
	if zeros < 0 {
		return 0, notWhole
	}
	if int64(len(digits))+zeros > int64(len(strconv.FormatInt(largest, 10))) {
		return 0, tooLarge
	}
	read, err := strconv.ParseInt(digits+strings.Repeat("0", int(zeros)), 10, 64)
	if err != nil || read > largest {
		return 0, tooLarge
	}
	if minus {
		read = -read
	}
	return read, fits
}
