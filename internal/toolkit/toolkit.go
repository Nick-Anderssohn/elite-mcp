// Package toolkit holds the rules every tool shares: building a tool's schema
// from its Go input type plus the limits and lists in its Def, the read-only
// annotation, a deadline for each call, turning any failure of a tool call
// into an error result the model can read, and a log line per call.
//
// A tool registers with Add and sees no MCP types. The server installs the
// per-call rules once with Protect.
package toolkit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ResultBudgetChars is the largest a tool result's JSON text may be, in
// characters. It is not enforced at run time: each tool has a test that its
// largest possible answer fits.
//
// It is the owner's choice, raised from 45,000 on 2026-12-10
// (docs/decisions.md, "The answer budget rises to 70,000 characters"). It
// is above a line of Claude Code's: a text result over 50,000 characters is
// moved into a file, and the model is given only its path, unless the tool
// sets _meta["anthropic/maxResultSizeChars"]
// (docs/research/stack-and-prior-art.md, the table of limits). No tool of
// this server sets it, so the budget does not promise that Claude Code
// gives the model an answer whole: an answer between that line and the
// budget passes every tool's test and is moved to a file there. Claude Code
// also warns about a result above 10,000 tokens, and its default maximum is
// 25,000 tokens; the budget promises to stay under neither.
const ResultBudgetChars = 70000

// Def describes one tool. Props refine the schema inferred from the tool's
// input type. A key is a JSON property name of that type, or, for a property
// that is a list of objects, that name, a dot and the JSON name of a
// property of its items: "modules.rating" refines the rating of every item
// of modules.
type Def struct {
	Name        string
	Description string
	OpenWorld   bool // true when the tool calls an outside service
	Props       map[string]Prop
}

// Prop refines one property of a tool's input schema.
type Prop struct {
	Enum         []string // allowed values. On an array property it applies to the items.
	Min          *float64 // the value must be this or more
	ExclusiveMin *float64 // the value must be more than this; for "a number above 0"
	Max          *float64
	MaxItems     *int // the most items a list property may hold
	Default      any
}

// Handler is what a tool implements. It sees no MCP types.
type Handler[In, Out any] func(ctx context.Context, in In) (Out, error)

// Add registers a tool. It returns an error for a Def that does not fit In,
// for example a Props key that is not a property of In.
//
// The input schema is inferred from In and refined from def.Props. The tool
// is annotated read-only, with the open-world hint from def.OpenWorld. The
// handler's Out value is returned as is, so the SDK sends both the structured
// result and its JSON text copy. An error made with UserError reaches the
// model unchanged; any other error reaches it as GenericFailure and its
// detail is logged by Protect.
func Add[In, Out any](s *mcp.Server, def Def, h Handler[In, Out]) error {
	if def.Name == "" {
		return errors.New("toolkit: a tool needs a name")
	}
	if def.Description == "" {
		return fmt.Errorf("toolkit: tool %q needs a description", def.Name)
	}
	if h == nil {
		return fmt.Errorf("toolkit: tool %q has no handler", def.Name)
	}
	in, err := inputSchema[In](def.Props)
	if err != nil {
		return fmt.Errorf("toolkit: tool %q: %w", def.Name, err)
	}
	openWorld := def.OpenWorld
	tool := &mcp.Tool{
		Name:        def.Name,
		Description: def.Description,
		InputSchema: in,
		Annotations: &mcp.ToolAnnotations{
			ReadOnlyHint:  true,
			OpenWorldHint: &openWorld,
		},
	}
	return addTool(s, tool, wrap(h))
}

// addTool calls mcp.AddTool, which panics on a tool it cannot register (for
// example an output type with no JSON schema), and returns that as an error.
// Nothing is registered when it panics.
func addTool[In, Out any](s *mcp.Server, tool *mcp.Tool, h mcp.ToolHandlerFor[In, Out]) (err error) {
	defer func() {
		if v := recover(); v != nil {
			err = fmt.Errorf("toolkit: tool %q: %v", tool.Name, v)
		}
	}()
	mcp.AddTool(s, tool, h)
	return nil
}

// wrap adapts a Handler to the SDK's handler type. It leaves the result's
// Content nil and sorts errors: a UserError goes to the model as written,
// anything else becomes an unexpectedError, whose text is GenericFailure. No
// error the SDK would send as a protocol error can leave here.
func wrap[In, Out any](h Handler[In, Out]) mcp.ToolHandlerFor[In, Out] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in In) (*mcp.CallToolResult, Out, error) {
		out, err := h(ctx, in)
		if err != nil {
			var zero Out
			var ue *userError
			if errors.As(err, &ue) {
				return nil, zero, ue
			}
			return nil, zero, &unexpectedError{err: err}
		}
		return nil, out, nil
	}
}

// inputSchema infers the schema of In and refines it from props. The result
// is resolved once here, with defaults checked, so a Def that does not fit is
// an error from Add rather than a panic in the SDK.
func inputSchema[In any](props map[string]Prop) (*jsonschema.Schema, error) {
	s, err := jsonschema.For[In](nil)
	if err != nil {
		return nil, fmt.Errorf("input schema: %w", err)
	}
	if s.Type != "object" {
		return nil, fmt.Errorf("input type must be a struct, so that its schema is an object; it is %v", kinds(s))
	}
	for _, key := range slices.Sorted(maps.Keys(props)) {
		ps, err := propertyAt(s, key)
		if err != nil {
			return nil, err
		}
		if err := refine(ps, props[key]); err != nil {
			return nil, fmt.Errorf("property %q: %w", key, err)
		}
	}
	if _, err := s.Resolve(&jsonschema.ResolveOptions{ValidateDefaults: true}); err != nil {
		return nil, fmt.Errorf("input schema: %w", err)
	}
	return s, nil
}

// propertyAt returns the schema of the property a Props key names in s, the
// input schema: a property of s, or, for a key "list.name", the property
// name of the items of s's list of objects list. Every item of a list shares
// one schema, so refining it refines every item. A key that names nothing is
// an error.
func propertyAt(s *jsonschema.Schema, key string) (*jsonschema.Schema, error) {
	list, name, nested := strings.Cut(key, ".")
	if !nested {
		ps, ok := s.Properties[key]
		if !ok {
			return nil, fmt.Errorf("Props key %q is not a property of the input type", key)
		}
		return ps, nil
	}
	ls, ok := s.Properties[list]
	if !ok {
		return nil, fmt.Errorf("Props key %q: %q is not a property of the input type", key, list)
	}
	if !hasKind(ls, "array") || ls.Items == nil || !hasKind(ls.Items, "object") {
		return nil, fmt.Errorf("Props key %q: %q is not a list of objects; it is %v", key, list, kinds(ls))
	}
	ps, ok := ls.Items.Properties[name]
	if !ok {
		return nil, fmt.Errorf("Props key %q: %q is not a property of the items of %q", key, name, list)
	}
	return ps, nil
}

// refine applies one Prop to the schema of one property.
func refine(s *jsonschema.Schema, p Prop) error {
	if len(p.Enum) > 0 {
		target := s
		if hasKind(s, "array") {
			target = s.Items
		}
		if target == nil || !hasKind(target, "string") {
			return fmt.Errorf("Enum needs a string property or a list of strings; this is %v", kinds(s))
		}
		target.Enum = make([]any, len(p.Enum))
		for i, v := range p.Enum {
			target.Enum[i] = v // a plain string, never a named string type
		}
	}
	if p.Min != nil || p.ExclusiveMin != nil || p.Max != nil {
		if !hasKind(s, "integer") && !hasKind(s, "number") {
			return fmt.Errorf("Min, ExclusiveMin and Max need a number property; this is %v", kinds(s))
		}
		lo := p.Min
		if lo == nil {
			lo = p.ExclusiveMin
		}
		if lo != nil && p.Max != nil && *lo > *p.Max {
			return fmt.Errorf("the least value %v is above the greatest %v", *lo, *p.Max)
		}
		if p.Min != nil {
			s.Minimum = p.Min
		}
		if p.ExclusiveMin != nil {
			s.ExclusiveMinimum = p.ExclusiveMin
		}
		if p.Max != nil {
			s.Maximum = p.Max
		}
	}
	if p.MaxItems != nil {
		if !hasKind(s, "array") {
			return fmt.Errorf("MaxItems needs a list property; this is %v", kinds(s))
		}
		if *p.MaxItems < 0 {
			return fmt.Errorf("MaxItems is %d, below 0", *p.MaxItems)
		}
		s.MaxItems = p.MaxItems
	}
	if p.Default != nil {
		b, err := json.Marshal(p.Default)
		if err != nil {
			return fmt.Errorf("Default: %w", err)
		}
		s.Default = b
	}
	return nil
}

// kinds lists the JSON types a schema allows.
func kinds(s *jsonschema.Schema) []string {
	if s.Type != "" {
		return []string{s.Type}
	}
	return s.Types
}

func hasKind(s *jsonschema.Schema, kind string) bool {
	return slices.Contains(kinds(s), kind)
}
