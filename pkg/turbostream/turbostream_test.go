package turbostream

import (
	"math"
	"reflect"
	"testing"
	"time"
)

func TestDecodeObjectsAndLists(t *testing.T) {
	// root {"a": 1, "list": [1, "x"], "again": 1} with the 1 stored once
	payload := `[{"_1":2,"_3":4,"_5":2},"a",1,"list",[2,6],"again","x"]`
	got, err := Decode(payload)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"a": 1.0, "list": []any{1.0, "x"}, "again": 1.0}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestDecodeConstants(t *testing.T) {
	payload := `[[-5,-7,-1,-2,-3,-4,-6,1],true]`
	got, err := Decode(payload)
	if err != nil {
		t.Fatal(err)
	}
	l := got.([]any)
	if l[0] != nil || l[1] != nil || l[2] != nil {
		t.Fatalf("null, undefined and hole should be nil: %#v", l[:3])
	}
	if !math.IsNaN(l[3].(float64)) {
		t.Fatalf("want NaN, got %v", l[3])
	}
	if !math.IsInf(l[4].(float64), -1) || !math.IsInf(l[6].(float64), 1) {
		t.Fatalf("infinities: %v %v", l[4], l[6])
	}
	if z := l[5].(float64); z != 0 || !math.Signbit(z) {
		t.Fatalf("want negative zero, got %v", z)
	}
	if l[7] != true {
		t.Fatalf("want true, got %v", l[7])
	}
}

func TestDecodeTyped(t *testing.T) {
	payload := `[[1,2,5,7,9,10],["D",86400000],["M",3,4],"k","v",["S",3,4],"x",["U","https://example.com/"],"y",["E","boom"],["R","a+","g"]]`
	got, err := Decode(payload)
	if err != nil {
		t.Fatal(err)
	}
	l := got.([]any)
	if d := l[0].(time.Time); !d.Equal(time.Unix(86400, 0)) {
		t.Fatalf("date: %v", d)
	}
	if m := l[1].(map[string]any); m["k"] != "v" {
		t.Fatalf("map: %#v", m)
	}
	if s := l[2].([]any); !reflect.DeepEqual(s, []any{"k", "v"}) {
		t.Fatalf("set: %#v", s)
	}
	if l[3] != "https://example.com/" {
		t.Fatalf("url: %#v", l[3])
	}
	if e, ok := l[4].(*Error); !ok || e.Message != "boom" {
		t.Fatalf("error: %#v", l[4])
	}
	if l[5] != "/a+/g" {
		t.Fatalf("regexp: %#v", l[5])
	}
}

func TestDecodePromise(t *testing.T) {
	payload := "[{\"_1\":2},\"later\",[\"P\",7]]\nP7:[{\"_1\":4},\"done\"]\n"
	got, err := Decode(payload)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"later": map[string]any{"later": "done"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v", got)
	}
}

func TestDecodeUnresolvedPromise(t *testing.T) {
	got, err := Decode(`[[1],["P",3]]`)
	if err != nil {
		t.Fatal(err)
	}
	if l := got.([]any); l[0] != nil {
		t.Fatalf("want nil, got %#v", l[0])
	}
}

func TestDecodeCycle(t *testing.T) {
	// a list that contains itself must not loop
	got, err := Decode(`[[0]]`)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := got.([]any); !ok {
		t.Fatalf("got %#v", got)
	}
}

func TestExtractHTML(t *testing.T) {
	page := []byte(`<script>window.__reactRouterContext.streamController.enqueue("[{\"_1\":2},\"a\",\"b \\\"q\\\"\"]\n");</script>` +
		`<script>window.__reactRouterContext.streamController.enqueue("P9:[1]\n");</script>`)
	got, err := DecodeHTML(page)
	if err != nil {
		t.Fatal(err)
	}
	if m := got.(map[string]any); m["a"] != `b "q"` {
		t.Fatalf("got %#v", got)
	}
	if _, err := DecodeHTML([]byte("<html></html>")); err != ErrNoStream {
		t.Fatalf("want ErrNoStream, got %v", err)
	}
}
