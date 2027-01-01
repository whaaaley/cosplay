// Package contract reads what a back end says about its procedures, as docs/contract.md describes it.
package contract

// Contract is what one domain of a back end offers.
type Contract struct {
	Procedures []Procedure
}

// Procedure is one thing that can be asked for.
type Procedure struct {
	Name    string
	Asks    string
	Input   []Field
	Gives   []Field
	Rows    *Rows
	Answers []string
	Adds    []string
	Removes []string
	Edits   []Edit
	Fails   string
}

// Rows says what each row of a list has.
type Rows struct {
	Of     string
	Fields []Field
	Limit  int64
}

// Key names the field with the row's own id, or nothing when a row comes without it.
func (r Rows) Key() string {
	for _, one := range r.Fields {
		if one.Type.Kind == "id" && one.Type.Table == r.Of {
			return one.Name
		}
	}
	return ""
}

// Edit names the fields a procedure changes in one table.
type Edit struct {
	Table  string
	Fields []string
}

// Field is a name with its type.
type Field struct {
	Name string
	Type Type
}

// Type is the form of a value. Kind says which of the other fields count.
type Type struct {
	Kind        string
	Least, Most int64
	Table       string
	Values      []string
	Item        *Type
	Fields      []Field
}

// Read gives the contract in text, or each mistake in it. File is the name that stands before each mistake.
func Read(file string, text []byte) (Contract, []string) {
	whole, broken := parse(text)
	if broken != "" {
		return Contract{}, []string{file + ":" + broken + ": this isn't JSON"}
	}
	r := &reading{file: file}
	var made Contract
	for _, one := range r.once("", whole) {
		switch one.key {
		case "version":
			if version, _ := one.whole(); version != 1 {
				r.wrong(one.at, "version", "1 is the only one there is")
			}
		case "procedures":
			if !one.isObject() {
				r.wrong(one.at, "procedures", "needs an object")
				continue
			}
			for _, procedure := range r.once("", one.node) {
				made.Procedures = append(made.Procedures, r.procedure(procedure.key, procedure.node))
			}
		default:
			r.wrong(one.named, one.key, "no such key")
		}
	}
	r.needs("", whole, "version", "procedures")
	if len(r.mistakes) > 0 {
		return Contract{}, r.lines()
	}
	return made, nil
}
