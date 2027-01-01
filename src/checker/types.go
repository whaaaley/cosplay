package checker

import (
	"fmt"
	"slices"
	"strings"

	"github.com/whaaaley/cosplay/src/contract"
)

// there says which names exist.
func there(names []string) string {
	if len(names) == 1 {
		return "There is " + names[0]
	}
	return "There are " + listed(names)
}

// do says that these do something, as in "shadcn does".
func do(names []string) string {
	if len(names) == 1 {
		return names[0] + " does"
	}
	return listed(names) + " do"
}

func listed(names []string) string {
	last := len(names) - 1
	return strings.Join(names[:last], ", ") + " and " + names[last]
}

func count(number int, what string) string {
	if number == 1 {
		return "1 " + what
	}
	return fmt.Sprintf("%d %ss", number, what)
}

// typeOf gives the type of a field, also of one in an opened row, such as chat.name.
func typeOf(fields []contract.Field, name string) (contract.Type, bool) {
	first, rest, isDeep := strings.Cut(name, ".")
	for _, one := range fields {
		if one.Name == first {
			if isDeep {
				return typeOf(present(one.Type).Fields, rest)
			}
			return one.Type, true
		}
	}
	return contract.Type{}, false
}

// present gives the type a value has when it is there.
func present(one contract.Type) contract.Type {
	if one.Kind == "optional" {
		return *one.Item
	}
	return one
}

// holds tells whether every value of the type given fits the type wanted.
func holds(wanted, given contract.Type) bool {
	if wanted.Kind == "optional" {
		return holds(*wanted.Item, present(given))
	}
	if wanted.Kind != given.Kind || wanted.Table != given.Table {
		return false
	}
	switch wanted.Kind {
	case "text", "number", "list":
		isWithin := wanted.Least <= given.Least && given.Most <= wanted.Most
		return isWithin && (wanted.Item == nil || holds(*wanted.Item, *given.Item))
	case "one":
		return !slices.ContainsFunc(given.Values, func(one string) bool { return !slices.Contains(wanted.Values, one) })
	case "fields":
		return !slices.ContainsFunc(wanted.Fields, func(one contract.Field) bool {
			kind, ok := typeOf(given.Fields, one.Name)
			return !ok || !holds(one.Type, kind)
		})
	}
	return true
}

// Shown writes a type as roleplay does.
func Shown(one contract.Type) string {
	switch one.Kind {
	case "text", "number":
		if one.Most == 0 && one.Least == 0 {
			return one.Kind
		}
		return fmt.Sprintf("%s(%d to %d)", one.Kind, one.Least, one.Most)
	case "id":
		return one.Table + ".id"
	case "article":
		return "articles.name"
	case "secret":
		return "the secret of " + one.Table
	case "one":
		return "one of " + strings.Join(one.Values, ", ")
	case "list":
		return fmt.Sprintf("list(%d to %d) of %s", one.Least, one.Most, Shown(*one.Item))
	case "optional":
		return "optional " + Shown(*one.Item)
	case "fields":
		return "another row"
	}
	return one.Kind
}
