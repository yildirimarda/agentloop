package engine

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Obj is a JSON object that remembers its key order, so that re-printing an input
// (jq's tojson) shows the keys as the engine wrote them.
type Obj struct {
	Keys []string
	M    map[string]any
}

// ParseLine reads one transcript line the way `fromjson? | objects` does: anything that is not a
// JSON object (a truncated last line, plain text) is skipped.
func ParseLine(line string) (*Obj, bool) {
	line = strings.TrimSpace(line)
	if line == "" || line[0] != '{' {
		return nil, false
	}
	dec := json.NewDecoder(strings.NewReader(line))
	dec.UseNumber()
	v, err := decodeValue(dec, 0)
	if err != nil {
		return nil, false
	}
	if _, err := dec.Token(); err != io.EOF { // trailing garbage
		return nil, false
	}
	o, ok := v.(*Obj)
	return o, ok
}

func decodeValue(dec *json.Decoder, depth int) (any, error) {
	if depth > 200 { // the Token API has no nesting limit of its own, and a deep line must not exhaust the stack
		return nil, errors.New("nested too deep")
	}
	t, err := dec.Token()
	if err != nil {
		return nil, err
	}
	d, isDelim := t.(json.Delim)
	if !isDelim {
		return t, nil
	}
	if d == '{' {
		o := &Obj{M: map[string]any{}}
		for dec.More() {
			kt, err := dec.Token()
			if err != nil {
				return nil, err
			}
			k := kt.(string)
			v, err := decodeValue(dec, depth+1)
			if err != nil {
				return nil, err
			}
			if _, dup := o.M[k]; !dup {
				o.Keys = append(o.Keys, k)
			}
			o.M[k] = v
		}
		if _, err := dec.Token(); err != nil {
			return nil, err
		}
		return o, nil
	}
	arr := []any{}
	for dec.More() {
		v, err := decodeValue(dec, depth+1)
		if err != nil {
			return nil, err
		}
		arr = append(arr, v)
	}
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	return arr, nil
}

// Get follows a path of object keys; a missing key or a non-object gives nil (jq's `.a.b?`).
func Get(v any, path ...string) any {
	for _, k := range path {
		o, ok := v.(*Obj)
		if !ok {
			return nil
		}
		v = o.M[k]
	}
	return v
}

// Truthy is jq's truth: everything except null and false.
func Truthy(v any) bool {
	if v == nil {
		return false
	}
	if b, ok := v.(bool); ok {
		return b
	}
	return true
}

// Or is jq's `a // b`: a unless it is null or false.
func Or(vs ...any) any {
	for _, v := range vs {
		if Truthy(v) {
			return v
		}
	}
	return nil
}

// Num returns the number a value holds (0 when it is not one), like `.x // 0` followed by arithmetic.
func Num(v any) float64 {
	if n, ok := v.(json.Number); ok {
		f, err := n.Float64()
		if err != nil || math.IsInf(f, 0) || math.IsNaN(f) {
			return 0
		}
		return f
	}
	return 0
}

// Compact prints a value as jq's tojson does: no spaces, keys in their original order.
func Compact(v any) string {
	var b bytes.Buffer
	writeJSON(&b, v)
	return b.String()
}

func writeJSON(b *bytes.Buffer, v any) {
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
		b.WriteString(x.String())
	case string:
		enc := json.NewEncoder(b)
		enc.SetEscapeHTML(false)
		var tmp bytes.Buffer
		e2 := json.NewEncoder(&tmp)
		e2.SetEscapeHTML(false)
		_ = e2.Encode(x)
		b.WriteString(strings.TrimSuffix(tmp.String(), "\n"))
		_ = enc
	case []any:
		b.WriteByte('[')
		for i, e := range x {
			if i > 0 {
				b.WriteByte(',')
			}
			writeJSON(b, e)
		}
		b.WriteByte(']')
	case *Obj:
		b.WriteByte('{')
		for i, k := range x.Keys {
			if i > 0 {
				b.WriteByte(',')
			}
			writeJSON(b, k)
			b.WriteByte(':')
			writeJSON(b, x.M[k])
		}
		b.WriteByte('}')
	}
}

// ToString is jq's tostring: strings as they are, anything else as compact JSON.
func ToString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return Compact(v)
}

// Slice is jq's .[from:to] on a string, counted in characters.
func Slice(s string, from, to int) string {
	if utf8.RuneCountInString(s) <= to {
		return s
	}
	r := []rune(s)
	return string(r[from:to])
}

var (
	reNewlines = regexp.MustCompile(`[\n\r]+`)
)

// GsubNL replaces runs of newlines and carriage returns, jq's gsub("[\\n\\r]+"; repl).
func GsubNL(s, repl string) string { return reNewlines.ReplaceAllString(s, repl) }
