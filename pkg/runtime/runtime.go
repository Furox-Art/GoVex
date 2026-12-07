package runtime

import (
	"context"
	"fmt"
	"html"
	"io"
	"reflect"
	"strconv"
	"strings"
	"sync"
)

// Component is implemented by every GoX component compiled by Vex.
type Component interface {
	Render(w io.Writer) error
}

// StyledComponent is optionally implemented by components declaring @style(...) or .css imports.
type StyledComponent interface {
	Styles() string
}

// RuleStyle is implemented by styles that compile responsive, pseudo-state, dark-mode,
// or container-query CSS rules into a generated CSS class.
type RuleStyle interface {
	HasRules() bool
	CompileClass() (className string, cssText string)
}

// AtRuleStyle is optionally implemented by styles that emit standalone deduplicated
// CSS at-rules (such as @keyframes) keyed by rule identifier.
type AtRuleStyle interface {
	CompileAtRules() (keys []string, rules []string)
}

// JSBridge executes @js(...) expressions on a connected browser client.
type JSBridge interface {
	ExecJS(code string, vars map[string]any)
	EvalJS(code string, vars map[string]any) (any, error)
}

type childEntry struct {
	comp     Component
	propsSig string
	seen     bool
}

// Context holds per-instance reactivity, event dispatch, child reconciliation, and @js bridge hooks.
type Context struct {
	ReqCtx   context.Context // HTTP/WebSocket request context (carries auth middleware values and cancellation)
	Bridge   JSBridge
	OnDirty  func()
	Handlers map[string]func(args []any)
	Binders  map[string]func(val string)

	mu         sync.Mutex
	children   map[string]*childEntry
	styleRules map[string]string
	styleOrder []string
}

// NewContext creates a new component runtime context.
func NewContext() *Context {
	return &Context{
		Handlers:   make(map[string]func(args []any)),
		Binders:    make(map[string]func(val string)),
		children:   make(map[string]*childEntry),
		styleRules: make(map[string]string),
	}
}

// BeginRender marks the start of a render pass so unused child instances can be pruned afterward
// and per-render dynamic style rules and event handlers start fresh.
func (c *Context) BeginRender() {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, entry := range c.children {
		entry.seen = false
	}
	c.Handlers = make(map[string]func(args []any))
	c.styleRules = make(map[string]string)
	c.styleOrder = nil
}

// EndRender prunes child component instances that were not rendered in the latest pass (prevents memory leaks).
func (c *Context) EndRender() {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for k, entry := range c.children {
		if !entry.seen {
			delete(c.children, k)
		}
	}
}

// MountChild reconciles a child component by key and props signature.
// If an instance already exists at `key` with the same `propsSig`, it is reused (preserving local state
// and avoiding redundant re-initialization). Otherwise a fresh instance is created via factory.
func (c *Context) MountChild(key, propsSig string, factory func() Component) Component {
	if c == nil {
		return factory()
	}
	c.mu.Lock()
	if c.children == nil {
		c.children = make(map[string]*childEntry)
	}
	if entry, ok := c.children[key]; ok && entry.propsSig == propsSig {
		entry.seen = true
		comp := entry.comp
		c.mu.Unlock()
		return comp
	}
	c.mu.Unlock()

	comp := factory()

	c.mu.Lock()
	c.children[key] = &childEntry{
		comp:     comp,
		propsSig: propsSig,
		seen:     true,
	}
	c.mu.Unlock()
	return comp
}

// ChildCount returns the number of currently mounted child component instances (for metrics/tests).
func (c *Context) ChildCount() int {
	if c == nil {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.children)
}

// HandlerCount returns the number of currently registered event handlers (for metrics/tests).
func (c *Context) HandlerCount() int {
	if c == nil {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.Handlers)
}

// PropsSig builds a deterministic string signature from component prop values.
func PropsSig(vals ...any) string {
	if len(vals) == 0 {
		return ""
	}
	return fmt.Sprint(vals...)
}

// RegisterBinder registers a state setter for an `<input bind={...}>` field.
func (c *Context) RegisterBinder(name string, setter func(val string)) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.Binders == nil {
		c.Binders = make(map[string]func(val string))
	}
	c.Binders[name] = setter
}

// SetBind updates a bound state field from client input.
func (c *Context) SetBind(name, val string) bool {
	if c == nil {
		return false
	}
	c.mu.Lock()
	setter, ok := c.Binders[name]
	c.mu.Unlock()
	if !ok {
		return false
	}
	setter(val)
	return true
}

// MarkDirty notifies the runtime that component state changed and a re-render is needed.
func (c *Context) MarkDirty() {
	if c != nil && c.OnDirty != nil {
		c.OnDirty()
	}
}

// ExecJS dispatches a fire-and-forget @js(...) call to the client browser.
func (c *Context) ExecJS(code string, vars map[string]any) {
	if c != nil && c.Bridge != nil {
		c.Bridge.ExecJS(code, vars)
	}
}

// EvalJS dispatches a typed @js[T](...) call and waits for the client's response.
// Browser return values are treated as untrusted input and safely coerced to T (or zero value on mismatch).
func EvalJS[T any](c *Context, code string, vars map[string]any) T {
	var zero T
	if c == nil || c.Bridge == nil {
		return zero
	}
	res, err := c.Bridge.EvalJS(code, vars)
	if err != nil || res == nil {
		return zero
	}
	if v, ok := res.(T); ok {
		return v
	}
	// Handle JSON number decoding (float64) when Go expects int or int64
	if f, ok := res.(float64); ok {
		switch any(zero).(type) {
		case int:
			return any(int(f)).(T)
		case int64:
			return any(int64(f)).(T)
		}
	}
	return zero
}

// RegisterHandler binds a server-side event handler ID to a callback.
func (c *Context) RegisterHandler(id string, fn func(args []any)) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.Handlers == nil {
		c.Handlers = make(map[string]func(args []any))
	}
	c.Handlers[id] = fn
}

// Dispatch invokes a registered server-side handler and triggers a re-render.
func (c *Context) Dispatch(id string, args []any) bool {
	if c == nil {
		return false
	}
	c.mu.Lock()
	fn, ok := c.Handlers[id]
	c.mu.Unlock()
	if !ok {
		return false
	}
	fn(args)
	c.MarkDirty()
	return true
}

// WriteEscaped writes a Go value to w with automatic HTML escaping (anti-XSS).
func WriteEscaped(w io.Writer, val any) error {
	switch v := val.(type) {
	case string:
		_, err := io.WriteString(w, html.EscapeString(v))
		return err
	case int:
		_, err := io.WriteString(w, strconv.Itoa(v))
		return err
	case int64:
		_, err := io.WriteString(w, strconv.FormatInt(v, 10))
		return err
	case bool:
		_, err := io.WriteString(w, strconv.FormatBool(v))
		return err
	case nil:
		return nil
	default:
		_, err := io.WriteString(w, html.EscapeString(fmt.Sprint(v)))
		return err
	}
}

// WriteAttr writes an escaped HTML attribute ` name="val"`.
func WriteAttr(w io.Writer, name string, val any) error {
	if _, err := io.WriteString(w, " "); err != nil {
		return err
	}
	if _, err := io.WriteString(w, name); err != nil {
		return err
	}
	if _, err := io.WriteString(w, `="`); err != nil {
		return err
	}
	if err := WriteEscaped(w, val); err != nil {
		return err
	}
	_, err := io.WriteString(w, `"`)
	return err
}

// RegisterStyle records a generated CSS rule block for a class name during the active render pass.
func (c *Context) RegisterStyle(className, css string) {
	if c == nil || className == "" || css == "" {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.styleRules == nil {
		c.styleRules = make(map[string]string)
	}
	if _, exists := c.styleRules[className]; !exists {
		c.styleRules[className] = css
		c.styleOrder = append(c.styleOrder, className)
	}
}

// CollectedCSS returns all deduplicated CSS rules registered during the render pass.
func (c *Context) CollectedCSS() string {
	if c == nil {
		return ""
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.styleOrder) == 0 {
		return ""
	}
	var b strings.Builder
	for _, cls := range c.styleOrder {
		b.WriteString(c.styleRules[cls])
	}
	return b.String()
}

// WriteClassAndStyle writes merged HTML class/style attributes for an element.
// When styleVal implements RuleStyle with HasRules(), it registers the compiled CSS class on ctx
// and merges it with any explicit classVal into a single `class="..."` attribute without inline `style`.
func WriteClassAndStyle(w io.Writer, ctx *Context, classVal, styleVal any) error {
	classStr := strings.TrimSpace(valueToString(classVal))

	if styleVal != nil && !isNilPtr(styleVal) {
		if ars, ok := styleVal.(AtRuleStyle); ok && ctx != nil {
			keys, rules := ars.CompileAtRules()
			for i := 0; i < len(keys) && i < len(rules); i++ {
				ctx.RegisterStyle(keys[i], rules[i])
			}
		}
		if rs, ok := styleVal.(RuleStyle); ok && rs.HasRules() {
			if cls, css := rs.CompileClass(); cls != "" {
				if ctx != nil && css != "" {
					ctx.RegisterStyle(cls, css)
				}
				merged := cls
				if classStr != "" {
					merged = classStr + " " + cls
				}
				return WriteAttr(w, "class", merged)
			}
		}
	}

	if classStr != "" {
		if err := WriteAttr(w, "class", classStr); err != nil {
			return err
		}
	}
	styleStr := valueToString(styleVal)
	if styleStr != "" {
		if err := WriteAttr(w, "style", styleStr); err != nil {
			return err
		}
	}
	return nil
}

func isNilPtr(v any) bool {
	rv := reflect.ValueOf(v)
	return rv.Kind() == reflect.Ptr && rv.IsNil()
}

func valueToString(val any) string {
	if val == nil || isNilPtr(val) {
		return ""
	}
	switch v := val.(type) {
	case string:
		return v
	case fmt.Stringer:
		return v.String()
	default:
		return fmt.Sprint(v)
	}
}

// Ternary provides Go-safe ternary evaluation for JSX expressions like `cond ? a : b`.
func Ternary[T any](cond bool, ifTrue, ifFalse T) T {
	if cond {
		return ifTrue
	}
	return ifFalse
}
