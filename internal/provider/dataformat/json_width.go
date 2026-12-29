package dataformat

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// formatJSONWithWidth pretty-prints JSON with a column width budget: an array
// whose elements are all scalars is packed onto a single line if it fits within
// width columns; everything else is emitted one member or element per line.
// Objects are never packed, so an object always sits alone on its line and the
// "}, {", "[{", and "}]" shapes cannot occur.
func formatJSONWithWidth(jsonBytes []byte, indent string, width int, escapeHTML bool) ([]byte, error) {
	var generic any
	dec := json.NewDecoder(bytes.NewReader(jsonBytes))
	dec.UseNumber()
	if err := dec.Decode(&generic); err != nil {
		return nil, err
	}
	var b strings.Builder
	b.Grow(len(jsonBytes))
	encodeWidthValue(&b, generic, indent, width, 0, 0, escapeHTML)
	return []byte(b.String()), nil
}

func encodeWidthValue(b *strings.Builder, v any, indent string, width, depth, col int, escapeHTML bool) {
	switch x := v.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		if x {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case json.Number:
		b.WriteString(string(x))
	case string:
		b.WriteString(jsonQuote(x, escapeHTML))
	case []any:
		encodeWidthArray(b, x, indent, width, depth, col, escapeHTML)
	case map[string]any:
		encodeWidthObject(b, x, indent, width, depth, escapeHTML)
	default:
		raw, err := json.Marshal(x)
		if err != nil {
			b.WriteString(fmt.Sprintf("%q", err.Error()))
			return
		}
		b.Write(raw)
	}
}

func encodeWidthObject(b *strings.Builder, m map[string]any, indent string, width, depth int, escapeHTML bool) {
	if len(m) == 0 {
		b.WriteString("{}")
		return
	}
	pad := strings.Repeat(indent, depth)
	childPad := strings.Repeat(indent, depth+1)

	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	b.WriteString("{\n")
	for i, k := range keys {
		keyLit := jsonQuote(k, escapeHTML)
		b.WriteString(childPad)
		b.WriteString(keyLit)
		b.WriteString(": ")
		encodeWidthValue(b, m[k], indent, width, depth+1, len(childPad)+len(keyLit)+2, escapeHTML)
		if i < len(keys)-1 {
			b.WriteByte(',')
		}
		b.WriteByte('\n')
	}
	b.WriteString(pad)
	b.WriteByte('}')
}

func encodeWidthArray(b *strings.Builder, arr []any, indent string, width, depth, col int, escapeHTML bool) {
	if len(arr) == 0 {
		b.WriteString("[]")
		return
	}
	if width > 0 && allScalars(arr) {
		if packed, ok := packScalarArray(arr, width-col, escapeHTML); ok {
			b.WriteString(packed)
			return
		}
	}

	pad := strings.Repeat(indent, depth)
	childPad := strings.Repeat(indent, depth+1)

	b.WriteString("[\n")
	for i, el := range arr {
		b.WriteString(childPad)
		encodeWidthValue(b, el, indent, width, depth+1, len(childPad), escapeHTML)
		if i < len(arr)-1 {
			b.WriteByte(',')
		}
		b.WriteByte('\n')
	}
	b.WriteString(pad)
	b.WriteByte(']')
}

func allScalars(arr []any) bool {
	for _, el := range arr {
		switch el.(type) {
		case []any, map[string]any:
			return false
		}
	}
	return true
}

func packScalarArray(arr []any, budget int, escapeHTML bool) (string, bool) {
	if budget < 2 {
		return "", false
	}
	var b strings.Builder
	b.WriteByte('[')
	for i, el := range arr {
		if i > 0 {
			b.WriteString(", ")
		}
		switch x := el.(type) {
		case nil:
			b.WriteString("null")
		case bool:
			if x {
				b.WriteString("true")
			} else {
				b.WriteString("false")
			}
		case json.Number:
			b.WriteString(string(x))
		case string:
			b.WriteString(jsonQuote(x, escapeHTML))
		default:
			raw, err := json.Marshal(x)
			if err != nil {
				return "", false
			}
			b.Write(raw)
		}
		if b.Len()+1 > budget {
			return "", false
		}
	}
	b.WriteByte(']')
	return b.String(), true
}
