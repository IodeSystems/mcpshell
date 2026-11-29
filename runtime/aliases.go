package runtime

import "strings"

// kv is an ordered key→value pair. Ordered slices are used instead of maps
// wherever the build order is observable (namespace object field order).
type kv struct{ k, v string }

// jsNamespaceAliases maps a JS global namespace to its { jsMethod → mcpshellCommand }.
var jsNamespaceAliases = []struct {
	name    string
	methods []kv
}{
	{"JSON", []kv{{"parse", "parseJson"}, {"stringify", "jsonStringify"}}},
	{"Math", []kv{
		{"floor", "floor"}, {"ceil", "ceil"}, {"round", "round"}, {"abs", "abs"},
		{"min", "min"}, {"max", "max"}, {"pow", "pow"},
	}},
	{"Object", []kv{
		{"keys", "keys"}, {"values", "values"}, {"entries", "entries"}, {"fromEntries", "fromEntries"},
		{"assign", "assign"}, {"groupBy", "groupBy"},
	}},
	{"console", []kv{{"log", "print"}}},
	{"Array", []kv{{"isArray", "isArray"}, {"from", "toArray"}, {"of", "arrayOf"}}},
	// Number and String are also callable: their constructor alias is __call.
	{"Number", []kv{
		{"isInteger", "isInteger"}, {"isFinite", "isFinite"}, {"isNaN", "isNaN"},
		{"parseFloat", "parseFloat"}, {"parseInt", "parseInt"},
	}},
	{"String", []kv{{"fromCharCode", "fromCharCode"}}},
}

// jsConstructorAliases maps JS constructor-style calls to mcpshell command names.
var jsConstructorAliases = []kv{
	{"String", "str"}, {"Number", "num"}, {"Boolean", "bool"},
	{"parseInt", "parseInt"}, {"parseFloat", "parseFloat"},
}

// mutatingArrayMethods are array methods that mutate-and-write-back via lvalue tracking.
var mutatingArrayMethods = map[string]bool{
	"push": true, "pop": true, "shift": true, "unshift": true, "splice": true,
}

// inPlaceArrayMethods change the array they are called on and return it, as
// in JS; the command of the same name (sort(xs), xs |> sort) returns a copy.
// toSorted and toReversed are the copying forms.
var inPlaceArrayMethods = map[string]bool{"sort": true, "reverse": true, "fill": true}

// jsMethodAliases maps JS method names to mcpshell command names, keyed by receiver type.
var jsMethodAliases = map[string]map[string]string{
	"array": {
		"toSorted":   "sort",
		"toReversed": "reverse",
		"with":       "withAt",
	},
	"string": {
		"toUpperCase": "upper",
		"toLowerCase": "lower",
		"matchAll":    "match",
		"search":      "test",
		"trimLeft":    "trimStart",
		"trimRight":   "trimEnd",
	},
}

// jsCommandAliases lets a JS method name work as a command too, so the call
// and pipe forms match the method form: [1, 2] |> includes(2) as well as
// [1, 2].includes(2). Only names that are not commands themselves (slice is).
var jsCommandAliases = map[string]string{
	"toUpperCase": "upper",
	"toLowerCase": "lower",
	"trimLeft":    "trimStart",
	"trimRight":   "trimEnd",
}

// jsMethodHints holds JS methods with no mcpshell equivalent → error hint text.
var jsMethodHints = map[string]map[string]string{
	"array": {},
}

// hexVal maps a hex digit to its value, or -1 if the rune is not one.
func hexVal(c rune) rune {
	switch {
	case c >= '0' && c <= '9':
		return c - '0'
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10
	}
	return -1
}

// unescapeString resolves backslash escapes in a regular (non-raw) string body.
func unescapeString(s string) string {
	if !strings.ContainsRune(s, '\\') {
		return s
	}
	var sb strings.Builder
	rs := []rune(s)
	for i := 0; i < len(rs); i++ {
		if rs[i] == '\\' && i+1 < len(rs) {
			switch rs[i+1] {
			case 'n':
				sb.WriteRune('\n')
			case 't':
				sb.WriteRune('\t')
			case 'r':
				sb.WriteRune('\r')
			case '\\':
				sb.WriteRune('\\')
			case '"':
				sb.WriteRune('"')
			case '\'':
				sb.WriteRune('\'')
			case '`':
				sb.WriteRune('`')
			case '$':
				sb.WriteRune('$')
			case 'x', 'u':
				n := 2
				if rs[i+1] == 'u' {
					n = 4
				}
				if i+2+n <= len(rs) {
					var v rune
					ok := true
					for k := 0; k < n; k++ {
						h := hexVal(rs[i+2+k])
						if h < 0 {
							ok = false
							break
						}
						v = v<<4 | h
					}
					if ok {
						sb.WriteRune(v)
						i += 1 + n
						continue
					}
				}
				sb.WriteRune('\\')
				sb.WriteRune(rs[i+1])
			default:
				sb.WriteRune('\\')
				sb.WriteRune(rs[i+1])
			}
			i++
		} else {
			sb.WriteRune(rs[i])
		}
	}
	return sb.String()
}
