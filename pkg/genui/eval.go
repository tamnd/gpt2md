package genui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/dop251/goja"
)

// Node is an evaluated element or text. Tag is empty for text.
type Node struct {
	Tag   string
	Attrs []Attr
	Kids  []*Node
	Text  string
}

// Attr is an evaluated attribute. Bare attributes have the value "true".
type Attr struct {
	Name, Value string
}

// Get returns the value of the named attribute.
func (n *Node) Get(name string) (string, bool) {
	for _, a := range n.Attrs {
		if a.Name == name {
			return a.Value, true
		}
	}
	return "", false
}

// prelude gives the widget runtime the hooks the markup calls. State hooks
// return their initial value and a setter that does nothing.
const prelude = `
var DIL = {
  useState: function(v) { return [typeof v === "function" ? v() : v, function() {}]; },
  useMemo: function(f) { return f(); },
  useCallback: function(f) { return f; },
  useRef: function(v) { return {current: v}; },
  useEffect: function() {},
};
// goja reads the first argument of Number.prototype.toLocaleString as a
// radix. Replace it with an en-US style grouping.
Number.prototype.toLocaleString = function(locale, opts) {
  var n = Number(this);
  if (!isFinite(n)) return String(n);
  var max = opts && opts.maximumFractionDigits !== undefined ? opts.maximumFractionDigits : 3;
  var min = opts && opts.minimumFractionDigits !== undefined ? opts.minimumFractionDigits : 0;
  var s = Math.abs(n).toFixed(max);
  var parts = s.split(".");
  var frac = parts[1] || "";
  while (frac.length > min && frac.charAt(frac.length - 1) === "0") frac = frac.slice(0, -1);
  var int = parts[0].replace(/\B(?=(\d{3})+(?!\d))/g, ",");
  return (n < 0 ? "-" : "") + int + (frac ? "." + frac : "");
};
var useState = DIL.useState, useMemo = DIL.useMemo, useRef = DIL.useRef, useEffect = DIL.useEffect;
`

type evaluator struct {
	vm    *goja.Runtime
	cache map[string]goja.Callable
}

// scope is the chain of loop variables: patterns and their values.
type scope struct {
	pats []string
	vals []goja.Value
	up   *scope
}

func newEvaluator(body []string) (*evaluator, error) {
	vm := goja.New()
	if _, err := vm.RunString(prelude); err != nil {
		return nil, err
	}
	for _, stmt := range body {
		if _, err := vm.RunString(stmt); err != nil {
			return nil, fmt.Errorf("genui: %s: %w", firstLine(stmt), err)
		}
	}
	return &evaluator{vm: vm, cache: map[string]goja.Callable{}}, nil
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	if len(s) > 60 {
		s = s[:60]
	}
	return s
}

// eval evaluates expr with the loop variables of sc in scope. Each loop level
// becomes a nested function, so an inner variable shadows an outer one.
func (ev *evaluator) eval(expr string, sc *scope) (goja.Value, error) {
	var levels []*scope
	for s := sc; s != nil; s = s.up {
		levels = append([]*scope{s}, levels...)
	}
	var src strings.Builder
	src.WriteString("(function(__v){")
	for _, l := range levels {
		src.WriteString("return (function(" + strings.Join(l.pats, ",") + "){")
	}
	src.WriteString("return (" + expr + ");")
	// Close the functions from the inside out, passing the values of each
	// level from the flat __v array.
	offsets := make([]int, len(levels))
	n := 0
	for i, l := range levels {
		offsets[i] = n
		n += len(l.pats)
	}
	for i := len(levels) - 1; i >= 0; i-- {
		var args []string
		for j := range levels[i].pats {
			args = append(args, "__v["+strconv.Itoa(offsets[i]+j)+"]")
		}
		src.WriteString("})(" + strings.Join(args, ",") + ");")
	}
	src.WriteString("})")

	key := src.String()
	fn, ok := ev.cache[key]
	if !ok {
		v, err := ev.vm.RunString(key)
		if err != nil {
			return nil, fmt.Errorf("genui: {%s}: %w", firstLine(expr), err)
		}
		fn, ok = goja.AssertFunction(v)
		if !ok {
			return nil, fmt.Errorf("genui: {%s}: not callable", firstLine(expr))
		}
		ev.cache[key] = fn
	}
	var vals []goja.Value
	for _, l := range levels {
		vals = append(vals, l.vals...)
	}
	arr := ev.vm.NewArray()
	for i, v := range vals {
		_ = arr.Set(strconv.Itoa(i), v)
	}
	out, err := fn(goja.Undefined(), arr)
	if err != nil {
		return nil, fmt.Errorf("genui: {%s}: %w", firstLine(expr), err)
	}
	return out, nil
}

// str converts a value to the text JavaScript would show. null, undefined,
// false and functions show as nothing.
func str(v goja.Value) string {
	if v == nil || goja.IsUndefined(v) || goja.IsNull(v) {
		return ""
	}
	if _, ok := goja.AssertFunction(v); ok {
		return ""
	}
	if b, ok := v.Export().(bool); ok && !b {
		return ""
	}
	return v.String()
}

func (ev *evaluator) build(ts []tmpl, sc *scope) ([]*Node, error) {
	var out []*Node
	for _, t := range ts {
		switch x := t.(type) {
		case textT:
			out = append(out, &Node{Text: x.s})
		case interpT:
			v, err := ev.eval(x.expr, sc)
			if err != nil {
				return nil, err
			}
			out = append(out, &Node{Text: str(v)})
		case elemT:
			n := &Node{Tag: x.name}
			for _, a := range x.attrs {
				val := a.val
				switch {
				case a.bare:
					val = "true"
				case a.expr:
					v, err := ev.eval(a.val, sc)
					if err != nil {
						return nil, err
					}
					if _, isFn := goja.AssertFunction(v); isFn {
						continue
					}
					if v == nil || goja.IsUndefined(v) || goja.IsNull(v) {
						continue
					}
					val = v.String()
					if arr, ok := v.Export().([]any); ok {
						parts := make([]string, len(arr))
						for i, e := range arr {
							parts[i] = fmt.Sprint(e)
						}
						val = strings.Join(parts, ",")
					}
				}
				n.Attrs = append(n.Attrs, Attr{Name: a.name, Value: val})
			}
			kids, err := ev.build(x.kids, sc)
			if err != nil {
				return nil, err
			}
			n.Kids = kids
			out = append(out, n)
		case eachT:
			v, err := ev.eval("Array.from("+x.list+" || [])", sc)
			if err != nil {
				return nil, err
			}
			obj := v.ToObject(ev.vm)
			length := int(obj.Get("length").ToInteger())
			if length == 0 {
				kids, err := ev.build(x.alt, sc)
				if err != nil {
					return nil, err
				}
				out = append(out, kids...)
			}
			for i := range length {
				item := obj.Get(strconv.Itoa(i))
				inner := &scope{pats: x.pats[:1], vals: []goja.Value{item}, up: sc}
				if len(x.pats) > 1 {
					inner.pats = x.pats
					inner.vals = append(inner.vals, ev.vm.ToValue(i))
				}
				kids, err := ev.build(x.kids, inner)
				if err != nil {
					return nil, err
				}
				out = append(out, kids...)
			}
		case ifT:
			done := false
			for i, c := range x.conds {
				v, err := ev.eval(c, sc)
				if err != nil {
					return nil, err
				}
				if v.ToBoolean() {
					kids, err := ev.build(x.kids[i], sc)
					if err != nil {
						return nil, err
					}
					out = append(out, kids...)
					done = true
					break
				}
			}
			if !done {
				kids, err := ev.build(x.alt, sc)
				if err != nil {
					return nil, err
				}
				out = append(out, kids...)
			}
		}
	}
	return out, nil
}
