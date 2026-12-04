package runtime

import (
	"fmt"
	"html"
	"io"
	"strconv"
)

// Component is implemented by every GoX component compiled by Vex.
type Component interface {
	Render(w io.Writer) error
}

// StyledComponent is optionally implemented by components declaring @style(...) or .css imports.
type StyledComponent interface {
	Styles() string
}

// JSBridge executes @js(...) expressions on a connected browser client.
// In Jour 3-4, the WebSocket session implements this interface.
type JSBridge interface {
	ExecJS(code string, vars map[string]any)
	EvalJS(code string, vars map[string]any) (any, error)
}

// Context holds per-instance reactivity, event dispatch, and @js bridge hooks.
type Context struct {
	Bridge   JSBridge
	OnDirty  func()
	Handlers map[string]func(args []any)
	Binders  map[string]func(val string)
}

// NewContext creates a new component runtime context.
func NewContext() *Context {
	return &Context{
		Handlers: make(map[string]func(args []any)),
		Binders:  make(map[string]func(val string)),
	}
}

// RegisterBinder registers a state setter for an `<input bind={...}>` field.
func (c *Context) RegisterBinder(name string, setter func(val string)) {
	if c == nil {
		return
	}
	if c.Binders == nil {
		c.Binders = make(map[string]func(val string))
	}
	c.Binders[name] = setter
}

// SetBind updates a bound state field from client input.
func (c *Context) SetBind(name, val string) bool {
	if c == nil || c.Binders == nil {
		return false
	}
	setter, ok := c.Binders[name]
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
func EvalJS[T any](c *Context, code string, vars map[string]any) T {
	var zero T
	if c == nil || c.Bridge == nil {
		return zero
	}
	res, err := c.Bridge.EvalJS(code, vars)
	if err != nil {
		return zero
	}
	if v, ok := res.(T); ok {
		return v
	}
	return zero
}

// RegisterHandler binds a server-side event handler ID to a callback.
func (c *Context) RegisterHandler(id string, fn func(args []any)) {
	if c == nil {
		return
	}
	if c.Handlers == nil {
		c.Handlers = make(map[string]func(args []any))
	}
	c.Handlers[id] = fn
}

// Dispatch invokes a registered server-side handler and triggers a re-render.
func (c *Context) Dispatch(id string, args []any) bool {
	if c == nil || c.Handlers == nil {
		return false
	}
	fn, ok := c.Handlers[id]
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

// Ternary provides Go-safe ternary evaluation for JSX expressions like `cond ? a : b`.
func Ternary[T any](cond bool, ifTrue, ifFalse T) T {
	if cond {
		return ifTrue
	}
	return ifFalse
}
