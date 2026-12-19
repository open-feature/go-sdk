package openfeature

import (
	"context"
	"maps"

	"github.com/open-feature/go-sdk/openfeature/internal"
)

// EvaluationContext provides ambient information for the purposes of flag evaluation
// The use of the constructor, NewEvaluationContext, is enforced to set EvaluationContext's fields in order
// to enforce immutability.
// https://openfeature.dev/specification/sections/evaluation-context
type EvaluationContext struct {
	targetingKey string // uniquely identifying the subject (end-user, or client service) of a flag evaluation
	attributes   map[string]any
}

// Attribute retrieves the attribute with the given key
func (e EvaluationContext) Attribute(key string) any {
	return e.attributes[key]
}

// TargetingKey returns the key uniquely identifying the subject (end-user, or client service) of a flag evaluation
func (e EvaluationContext) TargetingKey() string {
	return e.targetingKey
}

// Attributes returns a copy of the EvaluationContext's attributes
func (e EvaluationContext) Attributes() map[string]any {
	// copy attributes to new map to prevent mutation (maps are passed by reference)
	attrs := make(map[string]any, len(e.attributes))
	maps.Copy(attrs, e.attributes)

	return attrs
}

// NewEvaluationContext constructs an EvaluationContext
//
// targetingKey - uniquely identifying the subject (end-user, or client service) of a flag evaluation
// attributes - contextual data used in flag evaluation
func NewEvaluationContext(targetingKey string, attributes map[string]any) EvaluationContext {
	// copy attributes to new map to avoid reference being externally available, thereby enforcing immutability
	attrs := make(map[string]any, len(attributes))
	maps.Copy(attrs, attributes)

	return EvaluationContext{
		targetingKey: targetingKey,
		attributes:   attrs,
	}
}

// NewTargetlessEvaluationContext constructs an EvaluationContext with an empty targeting key
//
// attributes - contextual data used in flag evaluation
func NewTargetlessEvaluationContext(attributes map[string]any) EvaluationContext {
	return NewEvaluationContext("", attributes)
}

// ContextWithEvaluationContext returns a copy of ctx embedding the provided EvaluationContext.
func ContextWithEvaluationContext(ctx context.Context, ec EvaluationContext) context.Context {
	return context.WithValue(ctx, internal.TransactionContext, ec)
}

// WithTransactionContext constructs a TransactionContext.
//
// ctx - the context to embed the EvaluationContext in
// ec - the EvaluationContext to embed into the context
//
// Deprecated: WithTransactionContext will be removed in later versions. Use [ContextWithEvaluationContext] instead.
//
//go:fix inline
func WithTransactionContext(ctx context.Context, ec EvaluationContext) context.Context {
	return ContextWithEvaluationContext(ctx, ec)
}

// MergeTransactionContext merges the provided EvaluationContext with the current TransactionContext (if it exists).
//
// ctx - the context to pull existing TransactionContext from
// ec - the EvaluationContext to merge with the existing TransactionContext
//
// Deprecated: MergeTransactionContext will be removed in a future release. Use [EvaluationContextFromContext] and [ContextWithEvaluationContext] instead.
// Callers must merge contexts explicitly before storing: read existing := EvaluationContextFromContext(ctx), copy existing.Attributes(),
// overwrite with new attributes, choose the non-empty targeting key (preferring the new context, falling back to existing.TargetingKey()),
// and store via ContextWithEvaluationContext(ctx, NewEvaluationContext(targetingKey, attrs)).
func MergeTransactionContext(ctx context.Context, ec EvaluationContext) context.Context {
	oldTc := EvaluationContextFromContext(ctx)
	mergedTc := mergeContexts(ec, oldTc)
	return ContextWithEvaluationContext(ctx, mergedTc)
}

// EvaluationContextFromContext extracts the EvaluationContext from ctx.
// If no EvaluationContext exists, it returns an empty EvaluationContext.
func EvaluationContextFromContext(ctx context.Context) EvaluationContext {
	ec, ok := ctx.Value(internal.TransactionContext).(EvaluationContext)

	if !ok {
		return EvaluationContext{}
	}

	return ec
}

// TransactionContext extracts a EvaluationContext from the current
// golang.org/x/net/context. if no EvaluationContext exist, it will construct
// an empty EvaluationContext
//
// ctx - the context to pull EvaluationContext from
//
// Deprecated: TransactionContext will be removed in later versions. Use [EvaluationContextFromContext] instead.
//
//go:fix inline
func TransactionContext(ctx context.Context) EvaluationContext {
	return EvaluationContextFromContext(ctx)
}
