// Package internal contains internal identifiers for the OpenFeature SDK.
package internal

// ContextKey is just an empty struct. It exists so TransactionContext can be
// an immutable public variable with a unique type. It's immutable
// because nobody else can create a ContextKey, being unexported.
type ContextKey struct{}

// TransactionContext is the context key to use with golang.org/x/net/context's
// WithValue function to associate an EvaluationContext value with a context.
var TransactionContext ContextKey

// DomainContextKey is a distinct unexported struct type so Domain never collides
// with ContextKey{} values in context.Value lookups.
type DomainContextKey struct{}

// Domain is the context key used to pass the bound provider domain through context.Context.
var Domain DomainContextKey
