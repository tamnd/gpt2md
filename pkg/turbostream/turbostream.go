// Package turbostream decodes the turbo-stream format that React Router and
// Remix use to send loader data to the browser.
//
// The payload is a flat JSON array. Index 0 is the root value, and every
// container refers to its children by index into the same array, so a value
// that appears many times is stored once. Deferred values arrive later as
// extra lines of the form "P<id>:<json>".
//
// Decode returns plain Go values: map[string]any, []any, string, float64,
// bool, nil and time.Time. That is the shape encoding/json produces, so the
// result can be walked or re-encoded with no extra types.
package turbostream

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Constants for values that have no JSON form. A negative index in the payload
// names one of these.
const (
	Hole             = -1
	NaN              = -2
	NegativeInfinity = -3
	NegativeZero     = -4
	Null             = -5
	PositiveInfinity = -6
	Undefined        = -7
)

// ErrNoStream is returned by ExtractHTML when the page holds no stream data.
var ErrNoStream = errors.New("turbostream: no stream data in page")

// Error is the decoded form of an encoded Error value.
type Error struct {
	Message string `json:"message"`
}

func (e *Error) Error() string { return e.Message }

// Decode decodes a complete turbo-stream payload. The first line is the root
// array. Later lines that resolve promises ("P<id>:...") or reject them
// ("E<id>:...") are applied before the root is built, so a resolved promise
// appears in the result as its value.
func Decode(payload string) (any, error) {
	d := &decoder{
		cache:    map[int]any{},
		active:   map[int]bool{},
		promises: map[int]int{},
	}
	lines := strings.Split(strings.TrimSpace(payload), "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) == "" {
		return nil, errors.New("turbostream: empty payload")
	}
	if err := json.Unmarshal([]byte(lines[0]), &d.values); err != nil {
		return nil, fmt.Errorf("turbostream: root line: %w", err)
	}
	for _, line := range lines[1:] {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if err := d.deferred(line); err != nil {
			return nil, err
		}
	}
	return d.hydrate(0), nil
}

type decoder struct {
	values   []any
	cache    map[int]any
	active   map[int]bool
	promises map[int]int // promise id to the index of its value
}

// deferred applies one "P<id>:<json>" or "E<id>:<json>" line. The JSON is
// either a bare index into the values seen so far, or an array of new values
// whose first element is the resolved value.
func (d *decoder) deferred(line string) error {
	if len(line) < 3 || (line[0] != 'P' && line[0] != 'E') {
		return fmt.Errorf("turbostream: unexpected line %.40q", line)
	}
	colon := strings.IndexByte(line, ':')
	if colon < 0 {
		return fmt.Errorf("turbostream: unexpected line %.40q", line)
	}
	id, err := strconv.Atoi(line[1:colon])
	if err != nil {
		return fmt.Errorf("turbostream: bad promise id in %.40q", line)
	}
	var v any
	if err := json.Unmarshal([]byte(line[colon+1:]), &v); err != nil {
		return fmt.Errorf("turbostream: promise %d: %w", id, err)
	}
	switch x := v.(type) {
	case float64:
		d.promises[id] = int(x)
	case []any:
		d.promises[id] = len(d.values)
		d.values = append(d.values, x...)
	default:
		return fmt.Errorf("turbostream: promise %d: unexpected value", id)
	}
	if line[0] == 'E' {
		i := d.promises[id]
		if i >= 0 && i < len(d.values) {
			if s, ok := d.values[i].(string); ok {
				d.values[i] = []any{"E", s}
			}
		}
	}
	return nil
}

func constant(i int) any {
	switch i {
	case NaN:
		return math.NaN()
	case NegativeInfinity:
		return math.Inf(-1)
	case PositiveInfinity:
		return math.Inf(1)
	case NegativeZero:
		return math.Copysign(0, -1)
	}
	return nil // hole, null, undefined
}

func (d *decoder) index(v any) (int, bool) {
	f, ok := v.(float64)
	if !ok || f != math.Trunc(f) {
		return 0, false
	}
	return int(f), true
}

func (d *decoder) child(v any) any {
	if i, ok := d.index(v); ok {
		return d.hydrate(i)
	}
	return nil
}

func (d *decoder) hydrate(i int) any {
	if i < 0 {
		return constant(i)
	}
	if i >= len(d.values) {
		return nil
	}
	if v, ok := d.cache[i]; ok {
		return v
	}
	if d.active[i] {
		return nil // a cycle through a value that is still being built
	}
	d.active[i] = true
	defer delete(d.active, i)

	switch x := d.values[i].(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		d.cache[i] = out
		for k, v := range x {
			key := k
			if strings.HasPrefix(k, "_") {
				if ki, err := strconv.Atoi(k[1:]); err == nil && ki >= 0 && ki < len(d.values) {
					if s, ok := d.values[ki].(string); ok {
						key = s
					}
				}
			}
			out[key] = d.child(v)
		}
		return out
	case []any:
		if len(x) > 0 {
			if tag, ok := x[0].(string); ok {
				v := d.typed(tag, x[1:])
				d.cache[i] = v
				return v
			}
		}
		out := make([]any, len(x))
		d.cache[i] = out
		for j, v := range x {
			out[j] = d.child(v)
		}
		return out
	default:
		d.cache[i] = x
		return x
	}
}

// typed builds a value from a tagged array such as ["D", 1700000000000].
func (d *decoder) typed(tag string, args []any) any {
	arg := func(n int) any {
		if n < len(args) {
			return args[n]
		}
		return nil
	}
	str := func(n int) string {
		s, _ := arg(n).(string)
		return s
	}
	switch tag {
	case "D": // date, milliseconds since the epoch
		if f, ok := arg(0).(float64); ok {
			return time.UnixMilli(int64(f)).UTC()
		}
		return nil
	case "M": // map: key index, value index, repeated
		out := map[string]any{}
		for j := 0; j+1 < len(args); j += 2 {
			out[fmt.Sprint(d.child(args[j]))] = d.child(args[j+1])
		}
		return out
	case "S": // set
		out := make([]any, 0, len(args))
		for _, a := range args {
			out = append(out, d.child(a))
		}
		return out
	case "B", "U", "Y": // big integer, URL, symbol: kept as text
		return str(0)
	case "R": // regular expression
		return "/" + str(0) + "/" + str(1)
	case "E": // error
		return &Error{Message: str(0)}
	case "N": // object with a null prototype
		if m, ok := arg(0).(map[string]any); ok {
			idx := len(d.values)
			d.values = append(d.values, m)
			return d.hydrate(idx)
		}
		return map[string]any{}
	case "P", "Z": // promise, resolved by a later line
		if f, ok := arg(0).(float64); ok {
			if vi, ok := d.promises[int(f)]; ok {
				return d.hydrate(vi)
			}
		}
		return nil
	}
	return nil
}

var enqueueRE = regexp.MustCompile(`streamController\.enqueue\(("(?:[^"\\]|\\.)*")\)`)

// ExtractHTML pulls the turbo-stream payload out of a server rendered page.
// The page feeds the stream to the browser through one or more calls of the
// form streamController.enqueue("..."); each argument is a JSON string. The
// decoded chunks are joined in order.
func ExtractHTML(page []byte) (string, error) {
	matches := enqueueRE.FindAllSubmatch(page, -1)
	if len(matches) == 0 {
		return "", ErrNoStream
	}
	var b strings.Builder
	for _, m := range matches {
		var chunk string
		if err := json.Unmarshal(m[1], &chunk); err != nil {
			return "", fmt.Errorf("turbostream: chunk: %w", err)
		}
		b.WriteString(chunk)
		if !strings.HasSuffix(chunk, "\n") {
			b.WriteByte('\n')
		}
	}
	return b.String(), nil
}

// DecodeHTML is ExtractHTML followed by Decode.
func DecodeHTML(page []byte) (any, error) {
	payload, err := ExtractHTML(page)
	if err != nil {
		return nil, err
	}
	return Decode(payload)
}
