package security

import (
	"context"
	"fmt"
)

// SafeContext provides type-safe access to context values
// This prevents runtime panics from unsafe type assertions

type SafeContext struct {
	ctx context.Context
}

// NewSafeContext creates a new SafeContext wrapper
func NewSafeContext(ctx context.Context) *SafeContext {
	return &SafeContext{ctx: ctx}
}

// GetString retrieves a string value from context
func (sc *SafeContext) GetString(key string) (string, error) {
	val := sc.ctx.Value(key)
	if val == nil {
		return "", fmt.Errorf("key %q not found in context", key)
	}

	str, ok := val.(string)
	if !ok {
		return "", fmt.Errorf("key %q has invalid type %T, expected string", key, val)
	}

	return str, nil
}

// GetInt retrieves an int value from context
func (sc *SafeContext) GetInt(key string) (int, error) {
	val := sc.ctx.Value(key)
	if val == nil {
		return 0, fmt.Errorf("key %q not found in context", key)
	}

	i, ok := val.(int)
	if !ok {
		return 0, fmt.Errorf("key %q has invalid type %T, expected int", key, val)
	}

	return i, nil
}

// GetBool retrieves a bool value from context
func (sc *SafeContext) GetBool(key string) (bool, error) {
	val := sc.ctx.Value(key)
	if val == nil {
		return false, fmt.Errorf("key %q not found in context", key)
	}

	b, ok := val.(bool)
	if !ok {
		return false, fmt.Errorf("key %q has invalid type %T, expected bool", key, val)
	}

	return b, nil
}

// MustGetString retrieves a string value, panics if not found (use only when value is guaranteed)
func (sc *SafeContext) MustGetString(key string) string {
	val, err := sc.GetString(key)
	if err != nil {
		panic(err)
	}
	return val
}

// Context returns the underlying context.Context
func (sc *SafeContext) Context() context.Context {
	return sc.ctx
}
