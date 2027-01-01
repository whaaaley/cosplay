package layer

import "slices"

// Frame is what a screen sits in, with the slots a screen can fill.
type Frame struct {
	Name  string
	Slots []string
}

// Frames gives every frame, in the order of docs/layer.md. The first stands where nobody names one.
func Frames() []Frame {
	return []Frame{
		{Name: "workspace", Slots: []string{"main", "aside", "menu"}},
		{Name: "docs", Slots: []string{"main", "aside"}},
		{Name: "site", Slots: []string{"main"}},
		{Name: "plain", Slots: []string{"main"}},
	}
}

// Component shows or asks for something in a way of its own.
type Component struct {
	Name string
	// Shows is the kind of value it is for. A list has none.
	Shows string
}

// Components gives those for a value, for a field or for a list.
func Components(what string) []Component {
	return map[string][]Component{
		"value": {{"relativeTime", "time"}, {"link", "text"}, {"copyField", "text"}},
		"field": {{"textArea", "text"}},
		"list":  {{"bubbles", ""}},
	}[what]
}

// Setting is a part of the look, with the values it can have.
type Setting struct {
	Name   string
	Values []string
}

// Settings gives what a theme can set.
func Settings() []Setting {
	return []Setting{
		{Name: "accent", Values: []string{"blue", "green", "orange", "red", "violet"}},
		{Name: "corners", Values: []string{"round", "square"}},
		{Name: "spacing", Values: []string{"compact", "wide"}},
	}
}

// Ready gives the screens that come finished.
func Ready() []string { return []string{"signIn", "signUp"} }

// Has tells whether a frame has a slot.
func (f Frame) Has(slot string) bool { return slices.Contains(f.Slots, slot) }
