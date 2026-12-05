package toolkit_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// schemaView is the part of a JSON schema the tests look at.
type schemaView struct {
	Type                 any                   `json:"type"`
	Enum                 []any                 `json:"enum"`
	Items                *schemaView           `json:"items"`
	Minimum              *float64              `json:"minimum"`
	ExclusiveMinimum     *float64              `json:"exclusiveMinimum"`
	Maximum              *float64              `json:"maximum"`
	MaxItems             *int                  `json:"maxItems"`
	Default              any                   `json:"default"`
	Required             []string              `json:"required"`
	Properties           map[string]schemaView `json:"properties"`
	AdditionalProperties any                   `json:"additionalProperties"`
}

// listedTool returns the named tool as a client sees it.
func listedTool(t *testing.T, cs *mcp.ClientSession, name string) *mcp.Tool {
	t.Helper()
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	for _, tool := range res.Tools {
		if tool.Name == name {
			return tool
		}
	}
	t.Fatalf("tool %q is not listed", name)
	return nil
}

// inputSchemaOf returns the input schema of the named tool as a client sees it.
func inputSchemaOf(t *testing.T, cs *mcp.ClientSession, name string) schemaView {
	t.Helper()
	b, err := json.Marshal(listedTool(t, cs, name).InputSchema)
	if err != nil {
		t.Fatalf("marshal input schema: %v", err)
	}
	var v schemaView
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatalf("decode input schema: %v\n%s", err, b)
	}
	return v
}

func TestSchemaEnumComesFromList(t *testing.T) {
	// A domain list of a named string type, as later cycles have.
	type speed string
	speeds := []speed{"fast", "slow"}
	list := make([]string, len(speeds))
	for i, s := range speeds {
		list[i] = string(s)
	}

	type in struct {
		Speed string   `json:"speed"`
		Tags  []string `json:"tags,omitempty"`
	}
	s, _ := newServer(t, toolkit.Options{})
	mustAdd(t, s, toolkit.Def{
		Name: "pick",
		Props: map[string]toolkit.Prop{
			"speed": {Enum: list},
			"tags":  {Enum: list},
		},
	}, func(context.Context, in) (okOutput, error) { return okOutput{Message: "fine"}, nil })
	cs := mcptest.Connect(t, s, mcptest.Newest)

	schema := inputSchemaOf(t, cs, "pick")
	want := []any{"fast", "slow"}
	if got := schema.Properties["speed"].Enum; !reflect.DeepEqual(got, want) {
		t.Errorf("speed enum = %v, want %v", got, want)
	}
	tags := schema.Properties["tags"]
	if tags.Enum != nil {
		t.Errorf("tags has its own enum %v; the enum belongs on its items", tags.Enum)
	}
	if tags.Items == nil || !reflect.DeepEqual(tags.Items.Enum, want) {
		t.Errorf("tags items = %+v, want enum %v", tags.Items, want)
	}

	// The server holds calls to the lists.
	for _, args := range []map[string]any{
		{"speed": "medium"},
		{"speed": "fast", "tags": []string{"fast", "medium"}},
	} {
		if res := call(t, cs, "pick", args); !res.IsError {
			t.Errorf("arguments %v were accepted", args)
		}
	}
	if res := call(t, cs, "pick", map[string]any{"speed": "slow", "tags": []string{"fast"}}); res.IsError {
		t.Errorf("valid arguments were rejected: %s", mcptest.OnlyText(t, res))
	}
}

type pageInput struct {
	Limit    int     `json:"limit,omitempty"`
	Distance float64 `json:"distance,omitempty"`
}

func TestSchemaBoundsAndDefault(t *testing.T) {
	s, _ := newServer(t, toolkit.Options{})
	mustAdd(t, s, toolkit.Def{
		Name: "page",
		Props: map[string]toolkit.Prop{
			"limit":    {Min: ptr(1.0), Max: ptr(50.0), Default: 10},
			"distance": {ExclusiveMin: ptr(0.0), Max: ptr(500.0)},
		},
	}, func(_ context.Context, in pageInput) (pageInput, error) { return in, nil })
	cs := mcptest.Connect(t, s, mcptest.Newest)

	schema := inputSchemaOf(t, cs, "page")
	limit := schema.Properties["limit"]
	if limit.Minimum == nil || *limit.Minimum != 1 || limit.Maximum == nil || *limit.Maximum != 50 {
		t.Errorf("limit bounds = %v..%v, want 1..50", limit.Minimum, limit.Maximum)
	}
	if limit.Default != 10.0 {
		t.Errorf("limit default = %v, want 10", limit.Default)
	}
	dist := schema.Properties["distance"]
	if dist.ExclusiveMinimum == nil || *dist.ExclusiveMinimum != 0 || dist.Minimum != nil {
		t.Errorf("distance: exclusiveMinimum %v, minimum %v; want 0 and none", dist.ExclusiveMinimum, dist.Minimum)
	}
	if dist.Maximum == nil || *dist.Maximum != 500 {
		t.Errorf("distance maximum = %v, want 500", dist.Maximum)
	}

	// The default reaches the handler when the argument is left out.
	res := call(t, cs, "page", map[string]any{"distance": 20})
	if res.IsError {
		t.Fatalf("call failed: %s", mcptest.OnlyText(t, res))
	}
	var got pageInput
	if err := json.Unmarshal([]byte(mcptest.OnlyText(t, res)), &got); err != nil {
		t.Fatalf("decode result: %v", err)
	}
	if got.Limit != 10 || got.Distance != 20 {
		t.Errorf("handler saw %+v, want limit 10 (the default) and distance 20", got)
	}
}

func TestArgumentsOutsideSchemaAreRejected(t *testing.T) {
	type in struct {
		Kind  string  `json:"kind"`
		Count int     `json:"count,omitempty"`
		Above float64 `json:"above,omitempty"`
	}
	cases := []struct {
		name string
		args map[string]any
	}{
		{"wrong_enum_value", map[string]any{"kind": "gamma"}},
		{"unknown_property", map[string]any{"kind": "alpha", "colour": "red"}},
		{"number_above_max", map[string]any{"kind": "alpha", "count": 11}},
		{"number_below_min", map[string]any{"kind": "alpha", "count": 0}},
		{"number_not_above_exclusive_min", map[string]any{"kind": "alpha", "above": 0}},
		{"missing_required", map[string]any{"count": 3}},
	}
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		var runs atomic.Int32
		s, _ := newServer(t, toolkit.Options{})
		mustAdd(t, s, toolkit.Def{
			Name: "strict",
			Props: map[string]toolkit.Prop{
				"kind":  {Enum: []string{"alpha", "beta"}},
				"count": {Min: ptr(1.0), Max: ptr(10.0)},
				"above": {ExclusiveMin: ptr(0.0)},
			},
		}, func(context.Context, in) (okOutput, error) {
			runs.Add(1)
			return okOutput{Message: "fine"}, nil
		})
		cs := mcptest.Connect(t, s, p)

		for _, c := range cases {
			res := call(t, cs, "strict", c.args)
			if !res.IsError {
				t.Errorf("%s: arguments %v were accepted", c.name, c.args)
				continue
			}
			if text := mcptest.OnlyText(t, res); !strings.HasPrefix(text, `validating "arguments"`) {
				t.Errorf("%s: error text %q, want the SDK's argument check", c.name, text)
			}
		}
		if n := runs.Load(); n != 0 {
			t.Errorf("the handler ran %d times for rejected arguments", n)
		}
		if res := call(t, cs, "strict", map[string]any{"kind": "beta", "count": 10, "above": 0.5}); res.IsError {
			t.Errorf("valid arguments were rejected: %s", mcptest.OnlyText(t, res))
		}
		if n := runs.Load(); n != 1 {
			t.Errorf("the handler ran %d times for one valid call", n)
		}
	})
}

func TestAddRejectsUnknownProperty(t *testing.T) {
	s, _ := newServer(t, toolkit.Options{})
	err := toolkit.Add(s, toolkit.Def{
		Name:        "typo",
		Description: "A test tool.",
		Props:       map[string]toolkit.Prop{"limt": {Max: ptr(5.0)}},
	}, func(context.Context, pageInput) (okOutput, error) { return okOutput{}, nil })
	if err == nil {
		t.Fatal("Add accepted a Props key that is not a property of the input type")
	}
	if !strings.Contains(err.Error(), `"limt"`) {
		t.Errorf("error %q does not name the key", err)
	}

	addOK(t, s)
	cs := mcptest.Connect(t, s, mcptest.Newest)
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	for _, tool := range res.Tools {
		if tool.Name == "typo" {
			t.Error("the rejected tool was registered")
		}
	}
}

// TestAddRejectsDefsThatDoNotFit covers the other ways a Def can fail to fit
// its types. Each case names the check it is for by parts of the error it
// expects, so a case cannot pass on a different check, and each case checks
// that nothing was registered.
func TestAddRejectsDefsThatDoNotFit(t *testing.T) {
	type text struct {
		Name string `json:"name"`
	}
	type withChan struct {
		C chan int `json:"c"`
	}
	type intList struct {
		Ns []int `json:"ns"`
	}
	nop := func(context.Context, pageInput) (okOutput, error) { return okOutput{}, nil }
	def := func(props map[string]toolkit.Prop) toolkit.Def {
		return toolkit.Def{Name: "t", Description: "A test tool.", Props: props}
	}
	cases := []struct {
		name string
		add  func(*mcp.Server) error
		want []string // parts the error must contain
	}{
		{"no_name", func(s *mcp.Server) error {
			return toolkit.Add(s, toolkit.Def{Description: "A test tool."}, nop)
		}, []string{"needs a name"}},
		{"no_description", func(s *mcp.Server) error {
			return toolkit.Add(s, toolkit.Def{Name: "t"}, nop)
		}, []string{"needs a description"}},
		{"no_handler", func(s *mcp.Server) error {
			return toolkit.Add[pageInput, okOutput](s, def(nil), nil)
		}, []string{"has no handler"}},
		{"enum_on_number", func(s *mcp.Server) error {
			return toolkit.Add(s, def(map[string]toolkit.Prop{"limit": {Enum: []string{"a"}}}), nop)
		}, []string{`property "limit"`, "Enum needs a string property"}},
		{"enum_on_int_list", func(s *mcp.Server) error {
			return toolkit.Add(s, def(map[string]toolkit.Prop{"ns": {Enum: []string{"a"}}}),
				func(context.Context, intList) (okOutput, error) { return okOutput{}, nil })
		}, []string{`property "ns"`, "Enum needs a string property"}},
		{"bound_on_string", func(s *mcp.Server) error {
			return toolkit.Add(s, def(map[string]toolkit.Prop{"name": {Min: ptr(1.0)}}),
				func(context.Context, text) (okOutput, error) { return okOutput{}, nil })
		}, []string{`property "name"`, "need a number property"}},
		{"max_items_on_number", func(s *mcp.Server) error {
			return toolkit.Add(s, def(map[string]toolkit.Prop{"limit": {MaxItems: ptr(2)}}), nop)
		}, []string{`property "limit"`, "MaxItems needs a list property"}},
		{"max_items_below_zero", func(s *mcp.Server) error {
			return toolkit.Add(s, def(map[string]toolkit.Prop{"ns": {MaxItems: ptr(-1)}}),
				func(context.Context, intList) (okOutput, error) { return okOutput{}, nil })
		}, []string{`property "ns"`, "below 0"}},
		{"least_above_greatest", func(s *mcp.Server) error {
			return toolkit.Add(s, def(map[string]toolkit.Prop{"limit": {Min: ptr(5.0), Max: ptr(1.0)}}), nop)
		}, []string{`property "limit"`, "is above the greatest"}},
		{"exclusive_least_above_greatest", func(s *mcp.Server) error {
			return toolkit.Add(s, def(map[string]toolkit.Prop{"distance": {ExclusiveMin: ptr(5.0), Max: ptr(1.0)}}), nop)
		}, []string{`property "distance"`, "is above the greatest"}},
		{"default_outside_bounds", func(s *mcp.Server) error {
			return toolkit.Add(s, def(map[string]toolkit.Prop{"limit": {Max: ptr(5.0), Default: 9}}), nop)
		}, []string{"input schema", "/properties/limit", "maximum"}},
		{"default_not_in_enum", func(s *mcp.Server) error {
			return toolkit.Add(s, def(map[string]toolkit.Prop{"name": {Enum: []string{"a"}, Default: "b"}}),
				func(context.Context, text) (okOutput, error) { return okOutput{}, nil })
		}, []string{"input schema", "/properties/name", "enum"}},
		{"item_default_not_in_enum", func(s *mcp.Server) error {
			return toolkit.Add(s, def(map[string]toolkit.Prop{"parts.grade": {Enum: []string{"A"}, Default: "B"}}),
				func(context.Context, orderInput) (okOutput, error) { return okOutput{}, nil })
		}, []string{"input schema", "/properties/parts/items/properties/grade", "enum"}},
		{"item_bound_on_string", func(s *mcp.Server) error {
			return toolkit.Add(s, def(map[string]toolkit.Prop{"parts.name": {Min: ptr(1.0)}}),
				func(context.Context, orderInput) (okOutput, error) { return okOutput{}, nil })
		}, []string{`property "parts.name"`, "need a number property"}},
		{"default_not_encodable", func(s *mcp.Server) error {
			return toolkit.Add(s, def(map[string]toolkit.Prop{"limit": {Default: func() {}}}), nop)
		}, []string{`property "limit"`, "Default:"}},
		{"input_not_a_struct", func(s *mcp.Server) error {
			return toolkit.Add(s, def(nil), func(context.Context, string) (okOutput, error) { return okOutput{}, nil })
		}, []string{"input type must be a struct"}},
		{"input_without_schema", func(s *mcp.Server) error {
			return toolkit.Add(s, def(nil), func(context.Context, withChan) (okOutput, error) { return okOutput{}, nil })
		}, []string{"input schema", "chan int"}},
		{"output_without_schema", func(s *mcp.Server) error {
			return toolkit.Add(s, def(nil), func(context.Context, pageInput) (withChan, error) { return withChan{}, nil })
		}, []string{"output schema", "chan int"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, _ := newServer(t, toolkit.Options{})
			err := c.add(s)
			if err == nil {
				t.Fatal("Add returned no error")
			}
			for _, part := range c.want {
				if !strings.Contains(err.Error(), part) {
					t.Errorf("error %q does not contain %q", err, part)
				}
			}

			cs := mcptest.Connect(t, s, mcptest.Newest)
			res, lerr := cs.ListTools(context.Background(), nil)
			if lerr != nil {
				t.Fatalf("ListTools: %v", lerr)
			}
			if len(res.Tools) != 0 {
				t.Errorf("the rejected tool was registered: %d tools listed", len(res.Tools))
			}
		})
	}
}

func TestToolIsAnnotatedReadOnly(t *testing.T) {
	s, _ := newServer(t, toolkit.Options{})
	nop := func(context.Context, noInput) (okOutput, error) { return okOutput{}, nil }
	mustAdd(t, s, toolkit.Def{Name: "closed_world"}, nop)
	mustAdd(t, s, toolkit.Def{Name: "open_world", OpenWorld: true}, nop)
	cs := mcptest.Connect(t, s, mcptest.Newest)

	for name, open := range map[string]bool{"closed_world": false, "open_world": true} {
		a := listedTool(t, cs, name).Annotations
		if a == nil {
			t.Errorf("%s has no annotations", name)
			continue
		}
		if !a.ReadOnlyHint {
			t.Errorf("%s is not annotated read-only", name)
		}
		if a.OpenWorldHint == nil || *a.OpenWorldHint != open {
			t.Errorf("%s open-world hint = %v, want %v", name, a.OpenWorldHint, open)
		}
	}
}

type richOutput struct {
	Name   string   `json:"name"`
	Count  int      `json:"count"`
	Items  []string `json:"items"`
	Nested struct {
		Flag bool `json:"flag"`
	} `json:"nested"`
}

func TestResultHasStructuredValueAndJSONText(t *testing.T) {
	out := richOutput{Name: "Example", Count: 3, Items: []string{"a", "b"}}
	out.Nested.Flag = true
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		s, _ := newServer(t, toolkit.Options{})
		mustAdd(t, s, toolkit.Def{Name: "rich"}, func(context.Context, noInput) (richOutput, error) { return out, nil })
		cs := mcptest.Connect(t, s, p)

		res := call(t, cs, "rich", map[string]any{})
		if res.IsError {
			t.Fatalf("call failed: %s", mcptest.OnlyText(t, res))
		}
		want := remarshal(t, out)
		if got := remarshal(t, res.StructuredContent); !reflect.DeepEqual(got, want) {
			t.Errorf("structured content = %v, want %v", got, want)
		}
		var fromText any
		if err := json.Unmarshal([]byte(mcptest.OnlyText(t, res)), &fromText); err != nil {
			t.Fatalf("the text copy is not JSON: %v", err)
		}
		if !reflect.DeepEqual(fromText, want) {
			t.Errorf("text copy = %v, want %v", fromText, want)
		}
		if listedTool(t, cs, "rich").OutputSchema == nil {
			t.Error("the tool has no output schema")
		}
	})
}

// UserError is an ordinary error value: errors.As finds it through wrapping,
// and its text is the message.
func TestUserErrorText(t *testing.T) {
	err := toolkit.UserError("Try a wider radius.")
	if err.Error() != "Try a wider radius." {
		t.Errorf("text = %q", err.Error())
	}
	if errors.Unwrap(err) != nil {
		t.Error("a UserError wraps nothing")
	}
}

// orderInput has a list of objects, as a tool that takes several filters
// does, beside a plain list and a plain property.
type orderInput struct {
	Customer string      `json:"customer"`
	Tags     []string    `json:"tags,omitempty"`
	Parts    []orderPart `json:"parts,omitempty"`
}

type orderPart struct {
	Name   string  `json:"name"`
	Size   *int    `json:"size,omitempty"` // nil means any size; 0 is a size
	Grade  string  `json:"grade,omitempty"`
	Weight float64 `json:"weight,omitempty"`
}

// TestSchemaRefinesItemsOfObjectList checks that a dotted Props key refines
// the property of every item of a list of objects, with each kind of Prop,
// and that the server holds calls to the refined schema.
func TestSchemaRefinesItemsOfObjectList(t *testing.T) {
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		var runs atomic.Int32
		s, _ := newServer(t, toolkit.Options{})
		mustAdd(t, s, toolkit.Def{
			Name: "order",
			Props: map[string]toolkit.Prop{
				"parts":        {MaxItems: ptr(2)},
				"tags":         {MaxItems: ptr(3)},
				"parts.size":   {Min: ptr(0.0), Max: ptr(8.0)},
				"parts.grade":  {Enum: []string{"A", "B"}, Default: "B"},
				"parts.weight": {ExclusiveMin: ptr(0.0)},
			},
		}, func(context.Context, orderInput) (okOutput, error) {
			runs.Add(1)
			return okOutput{Message: "fine"}, nil
		})
		cs := mcptest.Connect(t, s, p)

		schema := inputSchemaOf(t, cs, "order")
		parts := schema.Properties["parts"]
		if parts.MaxItems == nil || *parts.MaxItems != 2 {
			t.Errorf("parts maxItems = %v, want 2", parts.MaxItems)
		}
		if tags := schema.Properties["tags"]; tags.MaxItems == nil || *tags.MaxItems != 3 {
			t.Errorf("tags maxItems = %v, want 3", tags.MaxItems)
		}
		if parts.Items == nil {
			t.Fatalf("parts has no item schema: %+v", parts)
		}
		item := parts.Items.Properties
		if !reflect.DeepEqual(parts.Items.Required, []string{"name"}) {
			t.Errorf("parts items required = %v, want [name]", parts.Items.Required)
		}
		if size := item["size"]; size.Minimum == nil || *size.Minimum != 0 || size.Maximum == nil || *size.Maximum != 8 {
			t.Errorf("parts.size bounds = %v..%v, want 0..8", size.Minimum, size.Maximum)
		}
		if grade := item["grade"]; !reflect.DeepEqual(grade.Enum, []any{"A", "B"}) || grade.Default != "B" {
			t.Errorf("parts.grade enum, default = %v, %v; want [A B], B", grade.Enum, grade.Default)
		}
		if w := item["weight"]; w.ExclusiveMinimum == nil || *w.ExclusiveMinimum != 0 {
			t.Errorf("parts.weight exclusiveMinimum = %v, want 0", w.ExclusiveMinimum)
		}
		if name := item["name"]; name.Enum != nil || name.Minimum != nil || name.Default != nil {
			t.Errorf("parts.name was refined: %+v", name)
		}
		// The top-level properties are untouched by the item keys.
		if c := schema.Properties["customer"]; c.Enum != nil || c.Default != nil {
			t.Errorf("customer was refined: %+v", c)
		}

		part := func(fields map[string]any) map[string]any {
			out := map[string]any{"name": "bolt"}
			for k, v := range fields {
				out[k] = v
			}
			return out
		}
		for name, args := range map[string]map[string]any{
			"size_above_max":        {"customer": "x", "parts": []any{part(map[string]any{"size": 9})}},
			"size_below_min":        {"customer": "x", "parts": []any{part(map[string]any{"size": -1})}},
			"grade_not_in_enum":     {"customer": "x", "parts": []any{part(map[string]any{"grade": "C"})}},
			"weight_not_above_zero": {"customer": "x", "parts": []any{part(map[string]any{"weight": 0})}},
			"second_item_wrong":     {"customer": "x", "parts": []any{part(nil), part(map[string]any{"size": 9})}},
			"too_many_items":        {"customer": "x", "parts": []any{part(nil), part(nil), part(nil)}},
			"too_many_tags":         {"customer": "x", "tags": []string{"a", "b", "c", "d"}},
			"item_without_name":     {"customer": "x", "parts": []any{map[string]any{"size": 1}}},
			"unknown_item_property": {"customer": "x", "parts": []any{part(map[string]any{"colour": "red"})}},
		} {
			if res := call(t, cs, "order", args); !res.IsError {
				t.Errorf("%s: arguments %v were accepted", name, args)
			}
		}
		if n := runs.Load(); n != 0 {
			t.Errorf("the handler ran %d times for rejected arguments", n)
		}
		valid := map[string]any{"customer": "x", "tags": []string{"a"}, "parts": []any{
			part(map[string]any{"size": 0, "grade": "A", "weight": 0.5}), part(nil),
		}}
		if res := call(t, cs, "order", valid); res.IsError {
			t.Errorf("valid arguments were rejected: %s", mcptest.OnlyText(t, res))
		}
	})
}

// TestAddRejectsUnknownItemProperty checks that a dotted Props key that
// names nothing is an error from Add that names the key, and that nothing is
// registered.
func TestAddRejectsUnknownItemProperty(t *testing.T) {
	cases := []struct {
		name string
		key  string
		want string
	}{
		{"no_such_item_property", "parts.colour", `"colour" is not a property of the items of "parts"`},
		{"no_such_list", "partz.size", `"partz" is not a property of the input type`},
		{"not_a_list", "customer.size", `"customer" is not a list of objects`},
		{"list_of_strings", "tags.size", `"tags" is not a list of objects`},
		{"two_levels", "parts.size.max", `"size.max" is not a property of the items of "parts"`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, _ := newServer(t, toolkit.Options{})
			err := toolkit.Add(s, toolkit.Def{
				Name:        "order",
				Description: "A test tool.",
				Props:       map[string]toolkit.Prop{c.key: {Max: ptr(5.0)}},
			}, func(context.Context, orderInput) (okOutput, error) { return okOutput{}, nil })
			if err == nil {
				t.Fatalf("Add accepted the Props key %q", c.key)
			}
			for _, part := range []string{fmt.Sprintf("%q", c.key), c.want} {
				if !strings.Contains(err.Error(), part) {
					t.Errorf("error %q does not contain %q", err, part)
				}
			}
			cs := mcptest.Connect(t, s, mcptest.Newest)
			res, lerr := cs.ListTools(context.Background(), nil)
			if lerr != nil {
				t.Fatalf("ListTools: %v", lerr)
			}
			if len(res.Tools) != 0 {
				t.Errorf("the rejected tool was registered: %d tools listed", len(res.Tools))
			}
		})
	}
}
