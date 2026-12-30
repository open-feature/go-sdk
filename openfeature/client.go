package openfeature

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"sync/atomic"
	"unicode/utf8"
)

// ClientMetadata provides a client's metadata
type ClientMetadata struct {
	domain string
}

// NewClientMetadata constructs ClientMetadata
// Allows for simplified hook test cases while maintaining immutability
func NewClientMetadata(domain string) ClientMetadata {
	return ClientMetadata{
		domain: domain,
	}
}

// Name returns the client's domain name
//
// Deprecated: Name() exists for historical compatibility, use [ClientMetadata.Domain] instead.
func (cm ClientMetadata) Name() string {
	return cm.domain
}

// Domain returns the client's domain
func (cm ClientMetadata) Domain() string {
	return cm.domain
}

// Client implements the behaviour required of an openfeature client
type Client struct {
	providerBinding   providerBindingFn
	clientEventing    clientEvent
	metadata          ClientMetadata
	hookList          atomic.Pointer[[]Hook]
	evaluationContext atomic.Pointer[EvaluationContext]
	domain            string
}

// interface guard to ensure that Client implements IClient
var _ IClient = (*Client)(nil)

// errors returned by the typed accessors when the resolved value is not of their type
var (
	errNotBoolean = errors.New("evaluated value is not a boolean")
	errNotString  = errors.New("evaluated value is not a string")
	errNotFloat64 = errors.New("evaluated value is not a float64")
	errNotInt64   = errors.New("evaluated value is not an int64")
)

// NewClient returns a new [Client] bound to the provider registered for the given domain.
func NewClient(domain string) *Client {
	return api().NewClient(WithDomain(domain))
}

// State returns the state of the associated provider
func (c *Client) State() State {
	return c.clientEventing.State(c.domain)
}

// Metadata returns the client's metadata
func (c *Client) Metadata() ClientMetadata {
	return c.metadata
}

// AddHooks appends to the client's collection of any previously added hooks.
// AddHooks must not be called concurrently with other calls to AddHooks
// (or any other method that modifies hooks). It is safe to call while
// flag evaluations are running.
func (c *Client) AddHooks(hooks ...Hook) {
	if len(hooks) == 0 {
		return
	}
	for {
		old := c.hookList.Load()
		var next []Hook
		if old != nil {
			next = make([]Hook, 0, len(*old)+len(hooks))
			next = append(next, *old...)
		}
		next = append(next, hooks...)
		if c.hookList.CompareAndSwap(old, &next) {
			return
		}
	}
}

// hooks returns the current snapshot of client hooks.
// The returned slice must not be modified.
func (c *Client) hooks() []Hook {
	if h := c.hookList.Load(); h != nil {
		return *h
	}
	return nil
}

// AddHandler allows to add Client level event handler
func (c *Client) AddHandler(eventType EventType, callback EventCallback) {
	c.clientEventing.AddClientHandler(c.metadata.Domain(), eventType, callback)
}

// RemoveHandler allows to remove Client level event handler
func (c *Client) RemoveHandler(eventType EventType, callback EventCallback) {
	c.clientEventing.RemoveClientHandler(c.metadata.Domain(), eventType, callback)
}

// SetEvaluationContext sets the client's evaluation context, replacing any
// previously set context. It should be called after the client is created
// and before it is used.
// SetEvaluationContext must not be called concurrently with other calls to
// SetEvaluationContext. It is safe to call while flag evaluations are running.
func (c *Client) SetEvaluationContext(evalCtx EvaluationContext) {
	c.evaluationContext.Store(&evalCtx)
}

// EvaluationContext returns the client's evaluation context
func (c *Client) EvaluationContext() EvaluationContext {
	evalCtx := c.evaluationContext.Load()
	if evalCtx == nil {
		return EvaluationContext{}
	}
	return *evalCtx
}

// Type represents the type of a flag
type Type int64

const (
	Boolean Type = iota
	String
	Float
	Int
	Object
)

func (t Type) String() string {
	return typeToString[t]
}

var typeToString = map[Type]string{
	Boolean: "bool",
	String:  "string",
	Float:   "float",
	Int:     "int",
	Object:  "object",
}

type EvaluationDetails struct {
	FlagKey  string
	FlagType Type
	ResolutionDetail
}

// GenericEvaluationDetails represents the result of the flag evaluation process.
type GenericEvaluationDetails[T any] struct {
	Value T
	EvaluationDetails
}

type (
	// BooleanEvaluationDetails represents the result of the flag evaluation process for boolean flags.
	BooleanEvaluationDetails = GenericEvaluationDetails[bool]
	// StringEvaluationDetails represents the result of the flag evaluation process for string flags.
	StringEvaluationDetails = GenericEvaluationDetails[string]
	// FloatEvaluationDetails represents the result of the flag evaluation process for float64 flags.
	FloatEvaluationDetails = GenericEvaluationDetails[float64]
	// IntEvaluationDetails represents the result of the flag evaluation process for int64 flags.
	IntEvaluationDetails = GenericEvaluationDetails[int64]
	// InterfaceEvaluationDetails represents the result of the flag evaluation process for Object flags.
	InterfaceEvaluationDetails = GenericEvaluationDetails[any]
)

type ResolutionDetail struct {
	Variant      string
	Reason       Reason
	ErrorCode    ErrorCode
	ErrorMessage string
	FlagMetadata FlagMetadata
}

// FlagMetadata is a structure which supports definition of arbitrary properties, with keys of type string, and values
// of type boolean, string, int64 or float64. This structure is populated by a provider for use by an Application
// Author (via the Evaluation API) or an Application Integrator (via hooks).
type FlagMetadata map[string]any

// GetString fetch string value from FlagMetadata.
// Returns an error if the key does not exist, or, the value is of the wrong type
func (f FlagMetadata) GetString(key string) (string, error) {
	v, ok := f[key]
	if !ok {
		return "", fmt.Errorf("key %s does not exist in FlagMetadata", key)
	}
	switch t := v.(type) {
	case string:
		return v.(string), nil
	default:
		return "", fmt.Errorf("wrong type for key %s, expected string, got %T", key, t)
	}
}

// GetBool fetch bool value from FlagMetadata.
// Returns an error if the key does not exist, or, the value is of the wrong type
func (f FlagMetadata) GetBool(key string) (bool, error) {
	v, ok := f[key]
	if !ok {
		return false, fmt.Errorf("key %s does not exist in FlagMetadata", key)
	}
	switch t := v.(type) {
	case bool:
		return v.(bool), nil
	default:
		return false, fmt.Errorf("wrong type for key %s, expected bool, got %T", key, t)
	}
}

// GetInt fetch int64 value from FlagMetadata. A float holding a whole number
// within the range of int64 is converted, so that metadata decoded from JSON,
// where every number is a float64, can be read.
// Returns an error if the key does not exist, or, the value is of the wrong type
// or cannot be converted without loss.
func (f FlagMetadata) GetInt(key string) (int64, error) {
	v, ok := f[key]
	if !ok {
		return 0, fmt.Errorf("key %s does not exist in FlagMetadata", key)
	}
	var float float64
	switch t := v.(type) {
	case int:
		return int64(v.(int)), nil
	case int8:
		return int64(v.(int8)), nil
	case int16:
		return int64(v.(int16)), nil
	case int32:
		return int64(v.(int32)), nil
	case int64:
		return v.(int64), nil
	case float32:
		float = float64(t)
	case float64:
		float = t
	default:
		return 0, fmt.Errorf("wrong type for key %s, expected integer, got %T", key, t)
	}
	// NaN differs from its truncation and the infinities are out of range.
	// math.MaxInt64 rounds up to 2^63 as a float64, which does not fit.
	if float != math.Trunc(float) || float < math.MinInt64 || float >= math.MaxInt64 {
		return 0, fmt.Errorf("wrong type for key %s, expected integer, got %T", key, v)
	}
	return int64(float), nil
}

// GetFloat fetch float64 value from FlagMetadata. An integer is converted if a
// float64 holds it exactly, as it does every integer up to 2^53 in magnitude.
// Returns an error if the key does not exist, or, the value is of the wrong type
// or cannot be converted without loss.
func (f FlagMetadata) GetFloat(key string) (float64, error) {
	v, ok := f[key]
	if !ok {
		return 0, fmt.Errorf("key %s does not exist in FlagMetadata", key)
	}
	switch t := v.(type) {
	case float32:
		return float64(t), nil
	case float64:
		return t, nil
	case int, int8, int16, int32, int64:
		// GetInt cannot fail for an integer type.
		integer, _ := f.GetInt(key)
		// Converting 2^63 back to int64 overflows, so it is ruled out first.
		if float := float64(integer); float < math.MaxInt64 && int64(float) == integer {
			return float, nil
		}
	}
	return 0, fmt.Errorf("wrong type for key %s, expected float, got %T", key, v)
}

// Option applies a change to EvaluationOptions
type Option func(*EvaluationOptions)

// EvaluationOptions should contain a list of hooks to be executed for a flag evaluation
type EvaluationOptions struct {
	hooks     []Hook
	hookHints HookHints
}

// HookHints returns evaluation options' hook hints
func (e EvaluationOptions) HookHints() HookHints {
	return e.hookHints
}

// Hooks returns evaluation options' hooks
func (e EvaluationOptions) Hooks() []Hook {
	return e.hooks
}

// WithHooks applies provided hooks.
func WithHooks(hooks ...Hook) Option {
	return func(options *EvaluationOptions) {
		options.hooks = hooks
	}
}

// WithHookHints applies provided hook hints.
func WithHookHints(hookHints HookHints) Option {
	return func(options *EvaluationOptions) {
		options.hookHints = hookHints
	}
}

// BooleanValue performs a flag evaluation that returns a boolean.
//
// Parameters:
//   - ctx is the standard go context struct used to manage requests (e.g. timeouts)
//   - flag is the key that uniquely identifies a particular flag
//   - defaultValue is returned if an error occurs
//   - evalCtx is the evaluation context used in a flag evaluation (not to be confused with ctx)
//   - options are optional additional evaluation options e.g. WithHooks & WithHookHints
func (c *Client) BooleanValue(ctx context.Context, flag string, defaultValue bool, evalCtx EvaluationContext, options ...Option) (bool, error) {
	details, err := c.BooleanValueDetails(ctx, flag, defaultValue, evalCtx, options...)
	if err != nil {
		return defaultValue, err
	}

	return details.Value, nil
}

// StringValue performs a flag evaluation that returns a string.
//
// Parameters:
//   - ctx is the standard go context struct used to manage requests (e.g. timeouts)
//   - flag is the key that uniquely identifies a particular flag
//   - defaultValue is returned if an error occurs
//   - evalCtx is the evaluation context used in a flag evaluation (not to be confused with ctx)
//   - options are optional additional evaluation options e.g. WithHooks & WithHookHints
func (c *Client) StringValue(ctx context.Context, flag string, defaultValue string, evalCtx EvaluationContext, options ...Option) (string, error) {
	details, err := c.StringValueDetails(ctx, flag, defaultValue, evalCtx, options...)
	if err != nil {
		return defaultValue, err
	}

	return details.Value, nil
}

// FloatValue performs a flag evaluation that returns a float64.
//
// Parameters:
//   - ctx is the standard go context struct used to manage requests (e.g. timeouts)
//   - flag is the key that uniquely identifies a particular flag
//   - defaultValue is returned if an error occurs
//   - evalCtx is the evaluation context used in a flag evaluation (not to be confused with ctx)
//   - options are optional additional evaluation options e.g. WithHooks & WithHookHints
func (c *Client) FloatValue(ctx context.Context, flag string, defaultValue float64, evalCtx EvaluationContext, options ...Option) (float64, error) {
	details, err := c.FloatValueDetails(ctx, flag, defaultValue, evalCtx, options...)
	if err != nil {
		return defaultValue, err
	}

	return details.Value, nil
}

// IntValue performs a flag evaluation that returns an int64.
//
// Parameters:
//   - ctx is the standard go context struct used to manage requests (e.g. timeouts)
//   - flag is the key that uniquely identifies a particular flag
//   - defaultValue is returned if an error occurs
//   - evalCtx is the evaluation context used in a flag evaluation (not to be confused with ctx)
//   - options are optional additional evaluation options e.g. WithHooks & WithHookHints
func (c *Client) IntValue(ctx context.Context, flag string, defaultValue int64, evalCtx EvaluationContext, options ...Option) (int64, error) {
	details, err := c.IntValueDetails(ctx, flag, defaultValue, evalCtx, options...)
	if err != nil {
		return defaultValue, err
	}

	return details.Value, nil
}

// ObjectValue performs a flag evaluation that returns an object.
//
// Parameters:
//   - ctx is the standard go context struct used to manage requests (e.g. timeouts)
//   - flag is the key that uniquely identifies a particular flag
//   - defaultValue is returned if an error occurs
//   - evalCtx is the evaluation context used in a flag evaluation (not to be confused with ctx)
//   - options are optional additional evaluation options e.g. WithHooks & WithHookHints
func (c *Client) ObjectValue(ctx context.Context, flag string, defaultValue any, evalCtx EvaluationContext, options ...Option) (any, error) {
	details, err := c.ObjectValueDetails(ctx, flag, defaultValue, evalCtx, options...)
	if err != nil {
		return defaultValue, err
	}

	return details.Value, nil
}

// BooleanValueDetails performs a flag evaluation that returns an evaluation details struct.
//
// Parameters:
//   - ctx is the standard go context struct used to manage requests (e.g. timeouts)
//   - flag is the key that uniquely identifies a particular flag
//   - defaultValue is returned if an error occurs
//   - evalCtx is the evaluation context used in a flag evaluation (not to be confused with ctx)
//   - options are optional additional evaluation options e.g. WithHooks & WithHookHints
func (c *Client) BooleanValueDetails(ctx context.Context, flag string, defaultValue bool, evalCtx EvaluationContext, options ...Option) (BooleanEvaluationDetails, error) {
	evalOptions := &EvaluationOptions{}
	for _, option := range options {
		option(evalOptions)
	}

	evalDetails, err := c.evaluate(ctx, flag, Boolean, defaultValue, evalCtx, *evalOptions)
	if err != nil {
		return BooleanEvaluationDetails{
			Value:             defaultValue,
			EvaluationDetails: evalDetails.EvaluationDetails,
		}, err
	}

	value, ok := evalDetails.Value.(bool)
	if !ok {
		return typeMismatchDetails(defaultValue, evalDetails.EvaluationDetails, errNotBoolean)
	}

	return BooleanEvaluationDetails{
		Value:             value,
		EvaluationDetails: evalDetails.EvaluationDetails,
	}, nil
}

// StringValueDetails performs a flag evaluation that returns an evaluation details struct.
//
// Parameters:
//   - ctx is the standard go context struct used to manage requests (e.g. timeouts)
//   - flag is the key that uniquely identifies a particular flag
//   - defaultValue is returned if an error occurs
//   - evalCtx is the evaluation context used in a flag evaluation (not to be confused with ctx)
//   - options are optional additional evaluation options e.g. WithHooks & WithHookHints
func (c *Client) StringValueDetails(ctx context.Context, flag string, defaultValue string, evalCtx EvaluationContext, options ...Option) (StringEvaluationDetails, error) {
	evalOptions := &EvaluationOptions{}
	for _, option := range options {
		option(evalOptions)
	}

	evalDetails, err := c.evaluate(ctx, flag, String, defaultValue, evalCtx, *evalOptions)
	if err != nil {
		return StringEvaluationDetails{
			Value:             defaultValue,
			EvaluationDetails: evalDetails.EvaluationDetails,
		}, err
	}

	value, ok := evalDetails.Value.(string)
	if !ok {
		return typeMismatchDetails(defaultValue, evalDetails.EvaluationDetails, errNotString)
	}

	return StringEvaluationDetails{
		Value:             value,
		EvaluationDetails: evalDetails.EvaluationDetails,
	}, nil
}

// FloatValueDetails performs a flag evaluation that returns an evaluation details struct.
//
// Parameters:
//   - ctx is the standard go context struct used to manage requests (e.g. timeouts)
//   - flag is the key that uniquely identifies a particular flag
//   - defaultValue is returned if an error occurs
//   - evalCtx is the evaluation context used in a flag evaluation (not to be confused with ctx)
//   - options are optional additional evaluation options e.g. WithHooks & WithHookHints
func (c *Client) FloatValueDetails(ctx context.Context, flag string, defaultValue float64, evalCtx EvaluationContext, options ...Option) (FloatEvaluationDetails, error) {
	evalOptions := &EvaluationOptions{}
	for _, option := range options {
		option(evalOptions)
	}

	evalDetails, err := c.evaluate(ctx, flag, Float, defaultValue, evalCtx, *evalOptions)
	if err != nil {
		return FloatEvaluationDetails{
			Value:             defaultValue,
			EvaluationDetails: evalDetails.EvaluationDetails,
		}, err
	}

	value, ok := evalDetails.Value.(float64)
	if !ok {
		return typeMismatchDetails(defaultValue, evalDetails.EvaluationDetails, errNotFloat64)
	}

	return FloatEvaluationDetails{
		Value:             value,
		EvaluationDetails: evalDetails.EvaluationDetails,
	}, nil
}

// IntValueDetails performs a flag evaluation that returns an evaluation details struct.
//
// Parameters:
//   - ctx is the standard go context struct used to manage requests (e.g. timeouts)
//   - flag is the key that uniquely identifies a particular flag
//   - defaultValue is returned if an error occurs
//   - evalCtx is the evaluation context used in a flag evaluation (not to be confused with ctx)
//   - options are optional additional evaluation options e.g. WithHooks & WithHookHints
func (c *Client) IntValueDetails(ctx context.Context, flag string, defaultValue int64, evalCtx EvaluationContext, options ...Option) (IntEvaluationDetails, error) {
	evalOptions := &EvaluationOptions{}
	for _, option := range options {
		option(evalOptions)
	}

	evalDetails, err := c.evaluate(ctx, flag, Int, defaultValue, evalCtx, *evalOptions)
	if err != nil {
		return IntEvaluationDetails{
			Value:             defaultValue,
			EvaluationDetails: evalDetails.EvaluationDetails,
		}, err
	}

	value, ok := evalDetails.Value.(int64)
	if !ok {
		return typeMismatchDetails(defaultValue, evalDetails.EvaluationDetails, errNotInt64)
	}

	return IntEvaluationDetails{
		Value:             value,
		EvaluationDetails: evalDetails.EvaluationDetails,
	}, nil
}

// ObjectValueDetails performs a flag evaluation that returns an evaluation details struct.
//
// Parameters:
//   - ctx is the standard go context struct used to manage requests (e.g. timeouts)
//   - flag is the key that uniquely identifies a particular flag
//   - defaultValue is returned if an error occurs
//   - evalCtx is the evaluation context used in a flag evaluation (not to be confused with ctx)
//   - options are optional additional evaluation options e.g. WithHooks & WithHookHints
func (c *Client) ObjectValueDetails(ctx context.Context, flag string, defaultValue any, evalCtx EvaluationContext, options ...Option) (InterfaceEvaluationDetails, error) {
	evalOptions := &EvaluationOptions{}
	for _, option := range options {
		option(evalOptions)
	}

	evalDetails, err := c.evaluate(ctx, flag, Object, defaultValue, evalCtx, *evalOptions)
	if err != nil {
		return InterfaceEvaluationDetails{
			Value:             defaultValue,
			EvaluationDetails: evalDetails.EvaluationDetails,
		}, err
	}

	return evalDetails, nil
}

// typeMismatchDetails builds the details a typed accessor returns when the resolved value is not of
// its type. The default value replaces the resolved one, so the reason reports an error rather than
// the provider's reason for a value that is not being returned.
func typeMismatchDetails[T any](defaultValue T, resolved EvaluationDetails, err error) (GenericEvaluationDetails[T], error) {
	details := GenericEvaluationDetails[T]{
		Value:             defaultValue,
		EvaluationDetails: resolved,
	}
	details.Reason = ErrorReason
	details.ErrorCode = TypeMismatchCode
	details.ErrorMessage = err.Error()

	return details, err
}

// Boolean performs a flag evaluation that returns a boolean. Any error
// encountered during the evaluation will result in the default value being
// returned. To explicitly handle errors, use [Client.BooleanValue] or [Client.BooleanValueDetails]
//
// Parameters:
//   - ctx is the standard go context struct used to manage requests (e.g. timeouts)
//   - flag is the key that uniquely identifies a particular flag
//   - defaultValue is returned if an error occurs
//   - evalCtx is the evaluation context used in a flag evaluation (not to be confused with ctx)
//   - options are optional additional evaluation options e.g. WithHooks & WithHookHints
func (c *Client) Boolean(ctx context.Context, flag string, defaultValue bool, evalCtx EvaluationContext, options ...Option) bool {
	value, _ := c.BooleanValue(ctx, flag, defaultValue, evalCtx, options...)

	return value
}

// String performs a flag evaluation that returns a string. Any error
// encountered during the evaluation will result in the default value being
// returned. To explicitly handle errors, use [Client.StringValue] or [Client.StringValueDetails]
//
// Parameters:
//   - ctx is the standard go context struct used to manage requests (e.g. timeouts)
//   - flag is the key that uniquely identifies a particular flag
//   - defaultValue is returned if an error occurs
//   - evalCtx is the evaluation context used in a flag evaluation (not to be confused with ctx)
//   - options are optional additional evaluation options e.g. WithHooks & WithHookHints
func (c *Client) String(ctx context.Context, flag string, defaultValue string, evalCtx EvaluationContext, options ...Option) string {
	value, _ := c.StringValue(ctx, flag, defaultValue, evalCtx, options...)

	return value
}

// Float performs a flag evaluation that returns a float64. Any error
// encountered during the evaluation will result in the default value being
// returned. To explicitly handle errors, use [Client.FloatValue] or [Client.FloatValueDetails]
//
// Parameters:
//   - ctx is the standard go context struct used to manage requests (e.g. timeouts)
//   - flag is the key that uniquely identifies a particular flag
//   - defaultValue is returned if an error occurs
//   - evalCtx is the evaluation context used in a flag evaluation (not to be confused with ctx)
//   - options are optional additional evaluation options e.g. WithHooks & WithHookHints
func (c *Client) Float(ctx context.Context, flag string, defaultValue float64, evalCtx EvaluationContext, options ...Option) float64 {
	value, _ := c.FloatValue(ctx, flag, defaultValue, evalCtx, options...)

	return value
}

// Int performs a flag evaluation that returns an int64. Any error
// encountered during the evaluation will result in the default value being
// returned. To explicitly handle errors, use [Client.IntValue] or [Client.IntValueDetails]
//
// Parameters:
//   - ctx is the standard go context struct used to manage requests (e.g. timeouts)
//   - flag is the key that uniquely identifies a particular flag
//   - defaultValue is returned if an error occurs
//   - evalCtx is the evaluation context used in a flag evaluation (not to be confused with ctx)
//   - options are optional additional evaluation options e.g. WithHooks & WithHookHints
func (c *Client) Int(ctx context.Context, flag string, defaultValue int64, evalCtx EvaluationContext, options ...Option) int64 {
	value, _ := c.IntValue(ctx, flag, defaultValue, evalCtx, options...)

	return value
}

// Object performs a flag evaluation that returns an object. Any error
// encountered during the evaluation will result in the default value being
// returned. To explicitly handle errors, use [Client.ObjectValue] or [Client.ObjectValueDetails]
//
// Parameters:
//   - ctx is the standard go context struct used to manage requests (e.g. timeouts)
//   - flag is the key that uniquely identifies a particular flag
//   - defaultValue is returned if an error occurs
//   - evalCtx is the evaluation context used in a flag evaluation (not to be confused with ctx)
//   - options are optional additional evaluation options e.g. WithHooks & WithHookHints
func (c *Client) Object(ctx context.Context, flag string, defaultValue any, evalCtx EvaluationContext, options ...Option) any {
	value, _ := c.ObjectValue(ctx, flag, defaultValue, evalCtx, options...)

	return value
}

// Track performs an action for tracking for occurrence  of a particular action or application state.
//
// Parameters:
//   - ctx is the standard go context struct used to manage requests (e.g. timeouts)
//   - trackingEventName is the event name to track
//   - evalCtx is the evaluation context used in a flag evaluation (not to be confused with ctx)
//   - trackingEventDetails defines optional data pertinent to a particular
func (c *Client) Track(ctx context.Context, trackingEventName string, evalCtx EvaluationContext, details TrackingEventDetails) {
	provider, evalCtx := c.forTracking(ctx, evalCtx)
	provider.Track(ctx, trackingEventName, evalCtx, details)
}

// forTracking return the TrackingHandler and the combination of EvaluationContext from api, transaction, client and invocation.
//
// The returned evaluation context MUST be merged in the order, with duplicate values being overwritten:
//   - API (global; lowest precedence)
//   - transaction
//   - client
//   - invocation (highest precedence)
func (c *Client) forTracking(ctx context.Context, evalCtx EvaluationContext) (Tracker, EvaluationContext) {
	provider, _, globalEvalCtx := c.providerBinding(c.metadata.domain)
	evalCtx = mergeContexts(evalCtx, c.EvaluationContext(), EvaluationContextFromContext(ctx), globalEvalCtx)
	trackingProvider, ok := provider.(Tracker)
	if !ok {
		trackingProvider = NoopProvider{}
	}
	return trackingProvider, evalCtx
}

func (c *Client) evaluate(
	ctx context.Context, flag string, flagType Type, defaultValue any, evalCtx EvaluationContext, options EvaluationOptions,
) (InterfaceEvaluationDetails, error) {
	evalDetails := InterfaceEvaluationDetails{
		Value: defaultValue,
		EvaluationDetails: EvaluationDetails{
			FlagKey:  flag,
			FlagType: flagType,
			ResolutionDetail: ResolutionDetail{
				// empty record rather than nil on the early returns, see #542
				FlagMetadata: FlagMetadata{},
			},
		},
	}

	if !utf8.Valid([]byte(flag)) {
		return evalDetails, NewParseErrorResolutionError("flag key is not a UTF-8 encoded string")
	}

	// ensure that the same provider & hooks are used across this transaction to avoid unexpected behaviour
	provider, globalHooks, globalEvalCtx := c.providerBinding(c.metadata.domain)

	evalCtx = mergeContexts(evalCtx, c.EvaluationContext(), EvaluationContextFromContext(ctx), globalEvalCtx) // API (global) -> transaction -> client -> invocation
	var clientHooks []Hook
	if ch := c.hookList.Load(); ch != nil {
		clientHooks = *ch
	}
	hooks := slices.Concat(globalHooks, clientHooks, options.hooks, provider.Hooks()) // API, Client, Invocation, Provider

	var err error
	hookCtx := HookContext{
		flagKey:           flag,
		flagType:          flagType,
		defaultValue:      defaultValue,
		clientMetadata:    c.metadata,
		providerMetadata:  provider.Metadata(),
		evaluationContext: evalCtx,
	}

	defer func() {
		c.finallyHooks(ctx, hookCtx, hooks, evalDetails, options)
	}()

	// bypass short-circuit logic for the Noop provider; it is essentially stateless and a "special case"
	if _, ok := provider.(NoopProvider); !ok {
		// short circuit if provider is in NOT READY state
		if c.State() == NotReadyState {
			evalDetails.Reason = ErrorReason
			evalDetails.ErrorCode = ProviderNotReadyCode
			evalDetails.ErrorMessage = ProviderNotReadyError.message
			c.errorHooks(ctx, hookCtx, hooks, ProviderNotReadyError, options)
			return evalDetails, ProviderNotReadyError
		}

		// short circuit if provider is in FATAL state
		if c.State() == FatalState {
			evalDetails.Reason = ErrorReason
			evalDetails.ErrorCode = ProviderFatalCode
			evalDetails.ErrorMessage = ProviderFatalError.message
			c.errorHooks(ctx, hookCtx, hooks, ProviderFatalError, options)
			return evalDetails, ProviderFatalError
		}
	}

	evalCtx, err = c.beforeHooks(ctx, hookCtx, hooks, options)
	hookCtx.evaluationContext = evalCtx
	if err != nil {
		err = fmt.Errorf("before hook: %w", err)
		c.errorHooks(ctx, hookCtx, hooks, err, options)
		return evalDetails, err
	}

	flatCtx := flattenContext(evalCtx)
	var resolution InterfaceResolutionDetail
	switch flagType {
	case Object:
		resolution = provider.ObjectEvaluation(ctx, flag, defaultValue, flatCtx)
	case Boolean:
		defValue := defaultValue.(bool)
		res := provider.BooleanEvaluation(ctx, flag, defValue, flatCtx)
		resolution.ProviderResolutionDetail = res.ProviderResolutionDetail
		resolution.Value = res.Value
	case String:
		defValue := defaultValue.(string)
		res := provider.StringEvaluation(ctx, flag, defValue, flatCtx)
		resolution.ProviderResolutionDetail = res.ProviderResolutionDetail
		resolution.Value = res.Value
	case Float:
		defValue := defaultValue.(float64)
		res := provider.FloatEvaluation(ctx, flag, defValue, flatCtx)
		resolution.ProviderResolutionDetail = res.ProviderResolutionDetail
		resolution.Value = res.Value
	case Int:
		defValue := defaultValue.(int64)
		res := provider.IntEvaluation(ctx, flag, defValue, flatCtx)
		resolution.ProviderResolutionDetail = res.ProviderResolutionDetail
		resolution.Value = res.Value
	}

	err = resolution.Error()
	if err != nil {
		err = fmt.Errorf("error code: %w", err)
		c.errorHooks(ctx, hookCtx, hooks, err, options)
		evalDetails.ResolutionDetail = resolution.ResolutionDetail()
		evalDetails.Reason = ErrorReason
		return evalDetails, err
	}
	evalDetails.Value = resolution.Value
	evalDetails.ResolutionDetail = resolution.ResolutionDetail()

	if err := c.afterHooks(ctx, hookCtx, hooks, evalDetails, options); err != nil {
		err = fmt.Errorf("after hook: %w", err)
		// Finally hooks must observe the same failed evaluation as the caller.
		evalDetails.Value = defaultValue
		evalDetails.Reason = ErrorReason
		evalDetails.ErrorCode = GeneralCode
		evalDetails.ErrorMessage = "after hook failed"
		evalDetails.Variant = ""
		c.errorHooks(ctx, hookCtx, hooks, err, options)
		return evalDetails, err
	}

	return evalDetails, nil
}

func flattenContext(evalCtx EvaluationContext) FlattenedContext {
	flatCtx := FlattenedContext{}
	if evalCtx.attributes != nil {
		flatCtx = evalCtx.Attributes()
	}
	if evalCtx.targetingKey != "" {
		flatCtx[TargetingKey] = evalCtx.targetingKey
	}
	return flatCtx
}

// beforeHooks executes the Before hook for each hook in the collection.
// Hooks are executed in forward order: API → Client → Invocation → Provider.
func (c *Client) beforeHooks(
	ctx context.Context, hookCtx HookContext, hooks []Hook, options EvaluationOptions,
) (EvaluationContext, error) {
	for _, hook := range hooks {
		resultEvalCtx, err := hook.Before(ctx, hookCtx, options.hookHints)
		if resultEvalCtx != nil {
			// Merge rather than replace, so a hook's contribution is visible to every
			// subsequent hook instead of being overwritten by it. The newest result takes
			// precedence over what earlier hooks contributed.
			hookCtx.evaluationContext = mergeContexts(*resultEvalCtx, hookCtx.evaluationContext)
		}
		if err != nil {
			return hookCtx.evaluationContext, err
		}
	}

	return hookCtx.evaluationContext, nil
}

// afterHooks executes the After hook for each hook in the collection.
// Hooks are executed in reverse order: Provider → Invocation → Client → API.
func (c *Client) afterHooks(
	ctx context.Context, hookCtx HookContext, hooks []Hook, evalDetails InterfaceEvaluationDetails, options EvaluationOptions,
) error {
	// reverse order
	for _, hook := range slices.Backward(hooks) {
		if err := hook.After(ctx, hookCtx, evalDetails, options.hookHints); err != nil {
			return err
		}
	}

	return nil
}

// errorHooks executes the Error hook for each hook in the collection.
// Hooks are executed in reverse order: Provider → Invocation → Client → API.
func (c *Client) errorHooks(ctx context.Context, hookCtx HookContext, hooks []Hook, err error, options EvaluationOptions) {
	// reverse order
	for _, hook := range slices.Backward(hooks) {
		hook.Error(ctx, hookCtx, err, options.hookHints)
	}
}

// finallyHooks executes the Finally hook for each hook in the collection.
// Hooks are executed in reverse order: Provider → Invocation → Client → API.
func (c *Client) finallyHooks(ctx context.Context, hookCtx HookContext, hooks []Hook, evalDetails InterfaceEvaluationDetails, options EvaluationOptions) {
	// reverse order
	for _, hook := range slices.Backward(hooks) {
		hook.Finally(ctx, hookCtx, evalDetails, options.hookHints)
	}
}

// merges attributes from the given EvaluationContexts with the nth EvaluationContext taking precedence in case
// of any conflicts with the (n+1)th EvaluationContext
func mergeContexts(evaluationContexts ...EvaluationContext) EvaluationContext {
	if len(evaluationContexts) == 0 {
		return EvaluationContext{}
	}

	// create copy to prevent mutation of given EvaluationContext
	mergedCtx := EvaluationContext{
		attributes:   evaluationContexts[0].Attributes(),
		targetingKey: evaluationContexts[0].targetingKey,
	}

	for i := 1; i < len(evaluationContexts); i++ {
		if mergedCtx.targetingKey == "" && evaluationContexts[i].targetingKey != "" {
			mergedCtx.targetingKey = evaluationContexts[i].targetingKey
		}

		for k, v := range evaluationContexts[i].attributes {
			_, ok := mergedCtx.attributes[k]
			if !ok {
				mergedCtx.attributes[k] = v
			}
		}
	}

	return mergedCtx
}
