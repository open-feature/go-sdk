package openfeature

import (
	"errors"
	"reflect"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

// Requirement 5.1.1 The provider MAY define a mechanism for signaling the occurrence of one of a set of events,
// including PROVIDER_READY, PROVIDER_ERROR, PROVIDER_CONFIGURATION_CHANGED and PROVIDER_STALE,
// with a provider event details payload.
func TestEventHandler_RegisterUnregisterEventProvider(t *testing.T) {
	t.Run("Accepts addition of eventing providers", func(t *testing.T) {
		eventingImpl := &ProviderEventing{}

		eventingProvider := struct {
			FeatureProvider
			EventHandler
		}{
			NoopProvider{},
			eventingImpl,
		}

		executor := newEventExecutor()
		defer executor.shutdown()
		executor.registerDefaultProvider(eventingProvider)

		if executor.defaultProviderReference.featureProvider != eventingProvider {
			t.Error("implementation should register default eventing provider")
		}

		executor.registerNamedEventingProvider("domain", eventingProvider)

		if _, ok := executor.namedProviderReference["domain"]; !ok {
			t.Errorf("implementation should register named eventing provider")
		}
	})
}

// Requirement 5.1.2 When a provider signals the occurrence of a particular event,
// the associated client and API event handlers MUST run.
func TestEventHandler_Eventing(t *testing.T) {
	t.Run("Simple API level event", func(t *testing.T) {
		t.Cleanup(resetSingleton)

		eventingImpl := &ProviderEventing{
			c: make(chan Event, 1),
		}

		eventingProvider := struct {
			FeatureProvider
			EventHandler
		}{
			NoopProvider{},
			eventingImpl,
		}

		err := SetProvider(eventingProvider)
		if err != nil {
			t.Fatal(err)
		}

		rsp := make(chan EventDetails)
		callBack := func(details EventDetails) {
			rsp <- details
		}

		eventType := ProviderConfigChange
		AddHandler(eventType, &callBack)

		fCh := []string{"flagA"}
		meta := EventMetadata{
			"key": NewEventMetadataString("value"),
		}

		// trigger event from provider implementation
		eventingImpl.Invoke(Event{
			EventType: eventType,
			ProviderEventDetails: ProviderEventDetails{
				Message:       "ReadyMessage",
				FlagChanges:   fCh,
				EventMetadata: meta,
			},
		})

		// wait for execution
		var result EventDetails
		select {
		case result = <-rsp:
			break
		case <-time.After(200 * time.Millisecond):
			t.Fatalf("timeout - event did not trigger")
		}
		if result.Message != "ReadyMessage" {
			t.Errorf("expected %s, but got %s", "EventMessage", result.Message)
		}

		if !slices.Equal(result.FlagChanges, fCh) {
			t.Errorf("flag changes are not equal")
		}

		if !reflect.DeepEqual(result.EventMetadata, meta) {
			t.Errorf("metadata are not equal")
		}
	})

	t.Run("Simple Client level event", func(t *testing.T) {
		t.Cleanup(resetSingleton)

		eventingImpl := &ProviderEventing{
			c: make(chan Event, 1),
		}

		// NoopProvider backed event supported provider
		eventingProvider := struct {
			FeatureProvider
			EventHandler
		}{
			NoopProvider{},
			eventingImpl,
		}

		// associated to client domain
		associatedName := "providerForClient"

		err := SetNamedProviderAndWait(associatedName, eventingProvider)
		if err != nil {
			t.Fatal(err)
		}

		rsp := make(chan EventDetails)
		callBack := func(details EventDetails) {
			rsp <- details
		}

		client := NewClient(associatedName)
		client.AddHandler(ProviderError, &callBack)

		fCh := []string{"flagA"}
		meta := EventMetadata{
			"key": NewEventMetadataString("value"),
		}

		// trigger event from provider implementation
		eventingImpl.Invoke(Event{
			ProviderName: eventingProvider.Metadata().Name,
			EventType:    ProviderError,
			ProviderEventDetails: ProviderEventDetails{
				Message:       "ReadyMessage",
				FlagChanges:   fCh,
				EventMetadata: meta,
			},
		})

		// wait for execution
		var result EventDetails
		select {
		case result = <-rsp:
			break
		case <-time.After(200 * time.Millisecond):
			t.Fatalf("timeout - event did not trigger")
		}

		if result.ProviderName != eventingProvider.Metadata().Name {
			t.Errorf("expected %s, but got %s", eventingProvider.Metadata().Name, result.ProviderName)
		}

		if result.Message != "ReadyMessage" {
			t.Errorf("expected %s, but got %s", "EventMessage", result.Message)
		}

		if !slices.Equal(result.FlagChanges, fCh) {
			t.Errorf("flag changes are not equal")
		}

		if !reflect.DeepEqual(result.EventMetadata, meta) {
			t.Errorf("metadata are not equal")
		}
	})
}

// Requirement 5.1.3 When a provider signals the occurrence of a particular event,
// event handlers on clients which are not associated with that provider MUST NOT run.
func TestEventHandler_clientAssociation(t *testing.T) {
	t.Cleanup(resetSingleton)

	eventingImpl := &ProviderEventing{
		c: make(chan Event, 1),
	}

	// eventing supported provider
	defaultProvider := struct {
		FeatureProvider
		EventHandler
	}{
		NoopProvider{},
		eventingImpl,
	}

	// default provider
	err := SetProviderAndWait(defaultProvider)
	if err != nil {
		t.Fatal(err)
	}

	// named provider(associated to domain someClient)
	err = SetNamedProviderAndWait("someClient", struct {
		FeatureProvider
		EventHandler
	}{
		NoopProvider{},
		&ProviderEventing{
			c: make(chan Event, 1),
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	rsp := make(chan EventDetails)
	callBack := func(details EventDetails) {
		rsp <- details
	}

	event := ProviderError
	client := NewClient("someClient")
	client.AddHandler(event, &callBack)

	// invoke default provider
	eventingImpl.Invoke(Event{
		ProviderName:         defaultProvider.Metadata().Name,
		EventType:            event,
		ProviderEventDetails: ProviderEventDetails{},
	})

	select {
	case <-rsp:
		t.Fatalf("incorrect association - executor must not have been invoked")
	case <-time.After(200 * time.Millisecond):
		break
	}
}

// Requirement 5.1.5: PROVIDER_ERROR events SHOULD populate the provider event
// details's error code field. Handlers must receive the error code the provider
// set on the event.
func TestEventHandler_ErrorCodeForwardedToHandlers(t *testing.T) {
	t.Cleanup(resetSingleton)

	eventingImpl := &ProviderEventing{
		c: make(chan Event, 1),
	}

	provider := struct {
		FeatureProvider
		EventHandler
	}{
		NoopProvider{},
		eventingImpl,
	}

	if err := SetProviderAndWait(provider); err != nil {
		t.Fatal(err)
	}

	// The provider is READY, so neither handler runs on registration.
	apiRsp := make(chan EventDetails, 1)
	apiCallback := func(e EventDetails) {
		apiRsp <- e
	}
	AddHandler(ProviderError, &apiCallback)

	clientRsp := make(chan EventDetails, 1)
	clientCallback := func(e EventDetails) {
		clientRsp <- e
	}
	NewDefaultClient().AddHandler(ProviderError, &clientCallback)

	eventingImpl.Invoke(Event{
		ProviderName: "provider",
		EventType:    ProviderError,
		ProviderEventDetails: ProviderEventDetails{
			Message:   "connection lost",
			ErrorCode: ProviderFatalCode,
		},
	})

	for name, rsp := range map[string]chan EventDetails{"api": apiRsp, "client": clientRsp} {
		select {
		case details := <-rsp:
			if details.Message != "connection lost" {
				t.Errorf("%s handler: got message %q, want %q", name, details.Message, "connection lost")
			}
			if details.ErrorCode != ProviderFatalCode {
				t.Errorf("%s handler: got error code %q, want %q", name, details.ErrorCode, ProviderFatalCode)
			}
		case <-time.After(time.Second):
			t.Errorf("%s handler: timed out waiting for callback", name)
		}
	}
}

// Requirement 5.1.5: only PROVIDER_ERROR events populate the error code field.
// An error code set on any other event type must not reach the handlers.
func TestEventHandler_ErrorCodeOnlyForProviderError(t *testing.T) {
	t.Cleanup(resetSingleton)

	eventingImpl := &ProviderEventing{
		c: make(chan Event, 1),
	}

	provider := struct {
		FeatureProvider
		EventHandler
	}{
		NoopProvider{},
		eventingImpl,
	}

	if err := SetProviderAndWait(provider); err != nil {
		t.Fatal(err)
	}

	apiRsp := make(chan EventDetails, 1)
	apiCallback := func(e EventDetails) {
		apiRsp <- e
	}
	AddHandler(ProviderStale, &apiCallback)

	clientRsp := make(chan EventDetails, 1)
	clientCallback := func(e EventDetails) {
		clientRsp <- e
	}
	NewDefaultClient().AddHandler(ProviderStale, &clientCallback)

	eventingImpl.Invoke(Event{
		ProviderName: "provider",
		EventType:    ProviderStale,
		ProviderEventDetails: ProviderEventDetails{
			Message:   "cache is stale",
			ErrorCode: ProviderFatalCode,
		},
	})

	for name, rsp := range map[string]chan EventDetails{"api": apiRsp, "client": clientRsp} {
		select {
		case details := <-rsp:
			if details.Message != "cache is stale" {
				t.Errorf("%s handler: got message %q, want %q", name, details.Message, "cache is stale")
			}
			if details.ErrorCode != "" {
				t.Errorf("%s handler: got error code %q, want none", name, details.ErrorCode)
			}
		case <-time.After(time.Second):
			t.Errorf("%s handler: timed out waiting for callback", name)
		}
	}
}

// Handlers run concurrently, so each one must get its own copy of the event's
// FlagChanges and EventMetadata. A handler that modifies them must not affect
// the other handlers or the event the provider emitted.
func TestEventHandler_HandlersGetOwnEventDetails(t *testing.T) {
	t.Cleanup(resetSingleton)

	eventingImpl := &ProviderEventing{
		c: make(chan Event, 1),
	}

	provider := struct {
		FeatureProvider
		EventHandler
	}{
		NoopProvider{},
		eventingImpl,
	}

	if err := SetProviderAndWait(provider); err != nil {
		t.Fatal(err)
	}

	// Each handler writes to the details it receives, then reports what it saw.
	modify := func(name string, rsp chan<- EventDetails) EventCallback {
		callback := func(e EventDetails) {
			e.EventMetadata[name] = NewEventMetadataBool(true)
			e.FlagChanges[0] = name
			rsp <- e
		}
		return &callback
	}

	apiRsp := make(chan EventDetails, 1)
	AddHandler(ProviderConfigChange, modify("api", apiRsp))

	clientRsp := make(chan EventDetails, 1)
	NewDefaultClient().AddHandler(ProviderConfigChange, modify("client", clientRsp))

	metadata := EventMetadata{"source": NewEventMetadataString("test")}
	flagChanges := []string{"flag"}
	eventingImpl.Invoke(Event{
		ProviderName: "provider",
		EventType:    ProviderConfigChange,
		ProviderEventDetails: ProviderEventDetails{
			FlagChanges:   flagChanges,
			EventMetadata: metadata,
		},
	})

	for name, rsp := range map[string]chan EventDetails{"api": apiRsp, "client": clientRsp} {
		select {
		case details := <-rsp:
			want := EventMetadata{"source": NewEventMetadataString("test"), name: NewEventMetadataBool(true)}
			if !reflect.DeepEqual(details.EventMetadata, want) {
				t.Errorf("%s handler: got event metadata %v, want %v", name, details.EventMetadata, want)
			}
			if !slices.Equal(details.FlagChanges, []string{name}) {
				t.Errorf("%s handler: got flag changes %v, want %v", name, details.FlagChanges, []string{name})
			}
		case <-time.After(time.Second):
			t.Errorf("%s handler: timed out waiting for callback", name)
		}
	}

	if !reflect.DeepEqual(metadata, EventMetadata{"source": NewEventMetadataString("test")}) {
		t.Errorf("event metadata emitted by the provider was modified: %v", metadata)
	}
	if !slices.Equal(flagChanges, []string{"flag"}) {
		t.Errorf("flag changes emitted by the provider were modified: %v", flagChanges)
	}
}

// Requirement 5.2.5 If a handler function terminates abnormally, other handler functions MUST run.
func TestEventHandler_ErrorHandling(t *testing.T) {
	t.Cleanup(resetSingleton)

	eventing := &ProviderEventing{
		c: make(chan Event, 1),
	}

	provider := struct {
		FeatureProvider
		EventHandler
	}{
		NoopProvider{},
		eventing,
	}

	failingCallback := func(e EventDetails) {
		panic("callback panic")
	}

	rsp := make(chan EventDetails, 1)
	successAPICallback := func(e EventDetails) {
		rsp <- e
	}

	rspClient := make(chan EventDetails, 1)
	successClientCallback := func(e EventDetails) {
		rspClient <- e
	}

	err := SetProvider(provider)
	if err != nil {
		t.Fatal(err)
	}

	successEventType := ProviderStale

	// api level handlers
	AddHandler(ProviderConfigChange, &failingCallback)
	AddHandler(successEventType, &successAPICallback)

	// provider association
	providerName := "providerA"

	client := NewClient(providerName)

	// client level handlers
	client.AddHandler(ProviderConfigChange, &failingCallback)
	client.AddHandler(successEventType, &successClientCallback)

	// trigger events manually
	go func() {
		eventing.Invoke(Event{
			ProviderName:         providerName,
			EventType:            successEventType,
			ProviderEventDetails: ProviderEventDetails{},
		})
	}()

	select {
	case <-rsp:
		break
	case <-time.After(200 * time.Millisecond):
		t.Error("API level callback timeout - executor recovery was not successful")
	}

	select {
	case <-rspClient:
		break
	case <-time.After(200 * time.Millisecond):
		t.Error("client callback timeout - executor recovery was not successful")
	}
}

// Requirement 5.2.5 If a handler function terminates abnormally, other handler functions MUST run.
// Covers the handler run on registration, which does not reach the event channel.
func TestEventHandler_ErrorHandlingOnRegistration(t *testing.T) {
	readyProvider := func() FeatureProvider {
		return struct {
			FeatureProvider
			EventHandler
		}{
			NoopProvider{},
			&ProviderEventing{c: make(chan Event, 1)},
		}
	}

	t.Run("panic in an api handler does not reach the caller", func(t *testing.T) {
		t.Cleanup(resetSingleton)
		require.NoError(t, SetProviderAndWait(readyProvider()))

		entered := make(chan struct{})
		panicking := func(e EventDetails) {
			close(entered)
			panic("api registration handler panic")
		}
		AddHandler(ProviderReady, &panicking)

		select {
		case <-entered:
		case <-time.After(200 * time.Millisecond):
			t.Fatal("timed out waiting for the panicking handler to run")
		}

		rsp := make(chan EventDetails, 1)
		surviving := func(e EventDetails) {
			rsp <- e
		}
		AddHandler(ProviderReady, &surviving)

		select {
		case <-rsp:
		case <-time.After(200 * time.Millisecond):
			t.Error("handler registered after the panicking one did not run")
		}
	})

	t.Run("panic in a client handler does not reach the caller", func(t *testing.T) {
		t.Cleanup(resetSingleton)
		require.NoError(t, SetProviderAndWait(readyProvider()))

		client := NewClient("domainA")

		entered := make(chan struct{})
		panicking := func(e EventDetails) {
			close(entered)
			panic("client registration handler panic")
		}
		client.AddHandler(ProviderReady, &panicking)

		select {
		case <-entered:
		case <-time.After(200 * time.Millisecond):
			t.Fatal("timed out waiting for the panicking handler to run")
		}

		rsp := make(chan EventDetails, 1)
		surviving := func(e EventDetails) {
			rsp <- e
		}
		client.AddHandler(ProviderReady, &surviving)

		select {
		case <-rsp:
		case <-time.After(200 * time.Millisecond):
			t.Error("handler registered after the panicking one did not run")
		}
	})

	t.Run("a handler may register another handler", func(t *testing.T) {
		t.Cleanup(resetSingleton)
		require.NoError(t, SetProviderAndWait(readyProvider()))

		registered := make(chan struct{})
		inner := func(e EventDetails) {}
		outer := func(e EventDetails) {
			AddHandler(ProviderStale, &inner)
			close(registered)
		}
		// on its own goroutine so the assertion below still reports if the
		// deadlock returns
		go AddHandler(ProviderReady, &outer)

		select {
		case <-registered:
		case <-time.After(time.Second):
			t.Error("re-entrant registration did not complete")
		}
	})
}

// Requirement 5.3.1 If the provider's initialize function terminates normally, PROVIDER_READY handlers MUST run.
func TestEventHandler_InitOfProvider(t *testing.T) {
	t.Run("for default provider in global handler scope", func(t *testing.T) {
		t.Cleanup(resetSingleton)

		eventingImpl := &ProviderEventing{
			c: make(chan Event, 1),
		}

		provider := struct {
			FeatureProvider
			EventHandler
		}{
			NoopProvider{},
			eventingImpl,
		}

		// callback
		rsp := make(chan EventDetails, 1)
		callback := func(e EventDetails) {
			rsp <- e
		}

		AddHandler(ProviderReady, &callback)
		err := SetProvider(provider)
		if err != nil {
			t.Fatal(err)
		}

		select {
		case <-rsp:
			break
		case <-time.After(200 * time.Millisecond):
			t.Errorf("timedout waiting for ready state callback, but got none")
		}
	})

	t.Run("for default provider with unassociated client handler", func(t *testing.T) {
		t.Cleanup(resetSingleton)

		eventingImpl := &ProviderEventing{
			c: make(chan Event, 1),
		}

		provider := struct {
			FeatureProvider
			EventHandler
		}{
			NoopProvider{},
			eventingImpl,
		}

		// callback
		rsp := make(chan EventDetails, 1)
		callback := func(e EventDetails) {
			rsp <- e
		}

		client := NewClient("clientWithNoProviderAssociation")
		client.AddHandler(ProviderReady, &callback)
		err := SetProvider(provider)
		if err != nil {
			t.Fatal(err)
		}

		select {
		case <-rsp:
			break
		case <-time.After(200 * time.Millisecond):
			t.Errorf("timedout waiting for ready state callback, but got none")
		}
	})

	t.Run("for named provider in client scope", func(t *testing.T) {
		t.Cleanup(resetSingleton)

		eventingImpl := &ProviderEventing{
			c: make(chan Event, 1),
		}

		provider := struct {
			FeatureProvider
			EventHandler
		}{
			NoopProvider{},
			eventingImpl,
		}

		// callback
		rsp := make(chan EventDetails, 1)
		callback := func(e EventDetails) {
			rsp <- e
		}

		client := NewClient("someClient")
		client.AddHandler(ProviderReady, &callback)

		err := SetNamedProvider("someClient", provider)
		if err != nil {
			t.Fatal(err)
		}

		select {
		case <-rsp:
			break
		case <-time.After(200 * time.Millisecond):
			t.Errorf("timedout waiting for ready state callback, but got none")
		}
	})

	t.Run("no callback for named provider with no associations", func(t *testing.T) {
		t.Cleanup(resetSingleton)

		eventingImpl := &ProviderEventing{
			c: make(chan Event, 1),
		}

		provider := struct {
			FeatureProvider
			EventHandler
		}{
			NoopProvider{},
			eventingImpl,
		}

		// callback
		rsp := make(chan EventDetails, 1)
		callback := func(e EventDetails) {
			rsp <- e
		}

		client := NewClient("someClient")
		client.AddHandler(ProviderReady, &callback)

		err := SetNamedProviderAndWait("providerWithoutClient", provider)
		if err != nil {
			t.Fatal(err)
		}

		eventingImpl.Invoke(Event{EventType: ProviderConfigChange})

		select {
		case <-rsp:
			t.Errorf("event must have not emitted")
		case <-time.After(200 * time.Millisecond):
			break
		}
	})
}

// Requirement 5.3.2 If the provider's initialize function terminates abnormally, PROVIDER_ERROR handlers MUST run.
func TestEventHandler_InitOfProviderError(t *testing.T) {
	t.Run("for default provider in global scope", func(t *testing.T) {
		t.Cleanup(resetSingleton)

		initFailingProvider := struct {
			FeatureProvider
			StateHandler
			EventHandler
		}{
			NoopProvider{},
			&stateHandlerForTests{
				initF: func(e EvaluationContext) error {
					return errors.New("init failed")
				},
			},
			&ProviderEventing{c: make(chan Event, 1)},
		}

		// callback
		rsp := make(chan EventDetails, 1)
		callback := func(e EventDetails) {
			rsp <- e
		}

		AddHandler(ProviderError, &callback)
		_ = SetProviderAndWait(initFailingProvider) // init fails; we only care that ProviderError handler runs

		select {
		case <-rsp:
			break
		case <-time.After(200 * time.Millisecond):
			t.Errorf("timedout waiting for ready state callback, but got none")
		}
	})

	t.Run("for default provider with unassociated client handler", func(t *testing.T) {
		t.Cleanup(resetSingleton)

		initFailingProvider := struct {
			FeatureProvider
			StateHandler
			EventHandler
		}{
			NoopProvider{},
			&stateHandlerForTests{
				initF: func(e EvaluationContext) error {
					return errors.New("init failed")
				},
			},
			&ProviderEventing{c: make(chan Event, 1)},
		}

		// callback
		rsp := make(chan EventDetails, 1)
		callback := func(e EventDetails) {
			rsp <- e
		}

		client := NewClient("clientWithNoProviderAssociation")
		client.AddHandler(ProviderError, &callback)

		_ = SetProviderAndWait(initFailingProvider) // init fails; we only care that ProviderError handler runs

		select {
		case <-rsp:
			break
		case <-time.After(200 * time.Millisecond):
			t.Errorf("timedout waiting for ready state callback, but got none")
		}
	})

	t.Run("for named provider in client scope", func(t *testing.T) {
		t.Cleanup(resetSingleton)

		initFailingProvider := struct {
			FeatureProvider
			StateHandler
			EventHandler
		}{
			NoopProvider{},
			&stateHandlerForTests{
				initF: func(e EvaluationContext) error {
					return errors.New("init failed")
				},
			},
			&ProviderEventing{c: make(chan Event, 1)},
		}

		// callback
		rsp := make(chan EventDetails, 1)
		callback := func(e EventDetails) {
			rsp <- e
		}

		client := NewClient("someClient")
		client.AddHandler(ProviderError, &callback)

		_ = SetNamedProviderAndWait("someClient", initFailingProvider) // init fails; we only care that ProviderError handler runs

		select {
		case <-rsp:
			break
		case <-time.After(200 * time.Millisecond):
			t.Errorf("timedout waiting for ready state callback, but got none")
		}
	})

	t.Run("no callback for named provider with no associations", func(t *testing.T) {
		t.Cleanup(resetSingleton)

		eventingImpl := &ProviderEventing{
			c: make(chan Event, 1),
		}

		provider := struct {
			FeatureProvider
			EventHandler
		}{
			NoopProvider{},
			eventingImpl,
		}

		// callback
		rsp := make(chan EventDetails, 1)
		callback := func(e EventDetails) {
			rsp <- e
		}

		client := NewClient("provider")
		client.AddHandler(ProviderError, &callback)

		err := SetNamedProviderAndWait("someClient", provider)
		if err != nil {
			t.Fatal(err)
		}

		eventingImpl.Invoke(Event{EventType: ProviderError})

		select {
		case <-rsp:
			t.Errorf("event must have not emitted")
		case <-time.After(200 * time.Millisecond):
			break
		}
	})
}

// Requirement 5.3.3 PROVIDER_READY handlers attached after the provider is already in a ready state MUST run immediately.
func TestEventHandler_ProviderReadiness(t *testing.T) {
	t.Run("for api level under default provider", func(t *testing.T) {
		t.Cleanup(resetSingleton)

		eventingImpl := &ProviderEventing{
			c: make(chan Event),
		}

		readyEventingProvider := struct {
			FeatureProvider
			EventHandler
		}{
			NoopProvider{},
			eventingImpl,
		}

		err := SetProvider(readyEventingProvider)
		if err != nil {
			t.Fatal(err)
		}

		rsp := make(chan EventDetails, 1)
		callback := func(e EventDetails) {
			rsp <- e
		}

		AddHandler(ProviderReady, &callback)

		select {
		case <-rsp:
			break
		case <-time.After(200 * time.Millisecond):
			t.Errorf("timedout waiting for ready state callback")
		}
	})

	t.Run("for domain associated handler", func(t *testing.T) {
		t.Cleanup(resetSingleton)

		eventingImpl := &ProviderEventing{
			c: make(chan Event),
		}

		readyEventingProvider := struct {
			FeatureProvider
			EventHandler
		}{
			NoopProvider{},
			eventingImpl,
		}

		clientAssociation := "clientA"
		err := SetNamedProviderAndWait(clientAssociation, readyEventingProvider)
		if err != nil {
			t.Fatal(err)
		}

		rsp := make(chan EventDetails, 1)
		callback := func(e EventDetails) {
			rsp <- e
		}

		client := api().NewClient(WithDomain(clientAssociation))
		client.AddHandler(ProviderReady, &callback)

		select {
		case <-rsp:
			break
		case <-time.After(200 * time.Millisecond):
			t.Errorf("timedout waiting for ready state callback")
		}
	})

	t.Run("for unassociated handler from default", func(t *testing.T) {
		t.Cleanup(resetSingleton)

		eventingImpl := &ProviderEventing{
			c: make(chan Event),
		}

		readyEventingProvider := struct {
			FeatureProvider
			EventHandler
		}{
			NoopProvider{},
			eventingImpl,
		}

		err := SetProviderAndWait(readyEventingProvider)
		if err != nil {
			t.Fatal(err)
		}

		rsp := make(chan EventDetails, 1)
		callback := func(e EventDetails) {
			rsp <- e
		}

		client := api().NewClient(WithDomain("someClient"))
		client.AddHandler(ProviderReady, &callback)

		select {
		case <-rsp:
			break
		case <-time.After(200 * time.Millisecond):
			t.Errorf("timedout waiting for ready state callback, but got none")
		}
	})

	t.Run("no event if provider is not ready", func(t *testing.T) {
		t.Cleanup(resetSingleton)

		notReadyEventingProvider := struct {
			FeatureProvider
			StateHandler
			EventHandler
		}{
			NoopProvider{},
			&stateHandlerForTests{
				initF: func(e EvaluationContext) error {
					return errors.New("some error from initialization")
				},
			},
			&ProviderEventing{},
		}

		err := SetProvider(notReadyEventingProvider)
		if err != nil {
			t.Fatal(err)
		}

		rsp := make(chan EventDetails, 1)
		callback := func(e EventDetails) {
			rsp <- e
		}

		client := api().NewClient(WithDomain("someClient"))
		client.AddHandler(ProviderReady, &callback)

		select {
		case <-rsp:
			t.Errorf("event must not emit for non ready provider")
		case <-time.After(200 * time.Millisecond):
			break
		}
	})

	t.Run("no event if subscribed for some other event", func(t *testing.T) {
		t.Cleanup(resetSingleton)

		readyEventingProvider := struct {
			FeatureProvider
			StateHandler
			EventHandler
		}{
			NoopProvider{},
			&stateHandlerForTests{
				initF: func(e EvaluationContext) error {
					return nil
				},
			},
			&ProviderEventing{},
		}

		err := SetProvider(readyEventingProvider)
		if err != nil {
			t.Fatal(err)
		}

		rsp := make(chan EventDetails, 1)
		callback := func(e EventDetails) {
			rsp <- e
		}

		client := NewClient("someClient")
		client.AddHandler(ProviderError, &callback)

		select {
		case <-rsp:
			t.Errorf("event must not emit for this handler")
		case <-time.After(200 * time.Millisecond):
			break
		}
	})
}

// Requirement 5.3.3, Spec version 0.7.0: Handlers attached after the
// provider is already in the associated state, MUST run immediately
func TestEventHandler_HandlersRunImmediately(t *testing.T) {
	t.Run("ready handler runs when provider ready", func(t *testing.T) {
		t.Cleanup(resetSingleton)

		eventingImpl := &ProviderEventing{
			c: make(chan Event, 1),
		}

		provider := struct {
			FeatureProvider
			EventHandler
		}{
			NoopProvider{},
			eventingImpl,
		}

		if err := SetProvider(provider); err != nil {
			t.Fatal(err)
		}

		rsp := make(chan EventDetails, 1)
		callback := func(e EventDetails) {
			rsp <- e
		}

		AddHandler(ProviderReady, &callback)

		select {
		case <-rsp:
			break
		case <-time.After(200 * time.Millisecond):
			t.Errorf("timed out waiting for callback")
		}
	})

	t.Run("error handler runs when provider error", func(t *testing.T) {
		t.Cleanup(resetSingleton)

		eventingImpl := &ProviderEventing{
			c: make(chan Event, 1),
		}

		provider := struct {
			FeatureProvider
			EventHandler
		}{
			NoopProvider{},
			eventingImpl,
		}

		if err := SetProviderAndWait(provider); err != nil {
			t.Fatal(err)
		}

		// Emit error event and wait for state transition before registering handler,
		// so that AddHandler fires on registration (spec 5.3.3).
		eventingImpl.Invoke(Event{EventType: ProviderError})
		eventually(t, func() bool {
			return NewDefaultClient().State() == ErrorState
		}, time.Second, time.Millisecond*100, "provider did not transition to ERROR state")

		rsp := make(chan EventDetails, 1)
		callback := func(e EventDetails) {
			rsp <- e
		}

		AddHandler(ProviderError, &callback)

		select {
		case <-rsp:
			break
		case <-time.After(200 * time.Millisecond):
			t.Errorf("timed out waiting for callback")
		}
	})

	t.Run("error handler runs when provider fatal", func(t *testing.T) {
		t.Cleanup(resetSingleton)

		eventingImpl := &ProviderEventing{
			c: make(chan Event, 1),
		}

		provider := struct {
			FeatureProvider
			EventHandler
		}{
			NoopProvider{},
			eventingImpl,
		}

		if err := SetProviderAndWait(provider); err != nil {
			t.Fatal(err)
		}

		// Reach FATAL before registering, so the handler can only fire
		// on registration (spec 5.3.3).
		eventingImpl.Invoke(Event{
			EventType: ProviderError,
			ProviderEventDetails: ProviderEventDetails{
				ErrorCode: ProviderFatalCode,
			},
		})
		eventually(t, func() bool {
			return NewDefaultClient().State() == FatalState
		}, time.Second, time.Millisecond*100, "provider did not transition to FATAL state")

		rsp := make(chan EventDetails, 1)
		callback := func(e EventDetails) {
			rsp <- e
		}

		AddHandler(ProviderError, &callback)

		select {
		case details := <-rsp:
			if details.Message != "provider is in fatal state" {
				t.Errorf("got message %q, want %q", details.Message, "provider is in fatal state")
			}
			if details.ErrorCode != ProviderFatalCode {
				t.Errorf("got error code %q, want %q", details.ErrorCode, ProviderFatalCode)
			}
		case <-time.After(200 * time.Millisecond):
			t.Errorf("timed out waiting for callback")
		}
	})

	t.Run("stale handler runs when provider stale", func(t *testing.T) {
		t.Cleanup(resetSingleton)

		eventingImpl := &ProviderEventing{
			c: make(chan Event, 1),
		}

		provider := struct {
			FeatureProvider
			EventHandler
		}{
			NoopProvider{},
			eventingImpl,
		}

		if err := SetProviderAndWait(provider); err != nil {
			t.Fatal(err)
		}

		// Emit stale event and wait for state transition before registering handler,
		// so that AddHandler fires on registration (spec 5.3.3).
		eventingImpl.Invoke(Event{EventType: ProviderStale})
		eventually(t, func() bool {
			return NewDefaultClient().State() == StaleState
		}, time.Second, time.Millisecond*100, "provider did not transition to STALE state")

		rsp := make(chan EventDetails, 1)
		callback := func(e EventDetails) {
			rsp <- e
		}

		AddHandler(ProviderStale, &callback)

		select {
		case <-rsp:
			break
		case <-time.After(200 * time.Millisecond):
			t.Errorf("timed out waiting for callback")
		}
	})

	t.Run("non-ready handler does not run when provider ready", func(t *testing.T) {
		t.Cleanup(resetSingleton)

		eventingImpl := &ProviderEventing{
			c: make(chan Event, 1),
		}

		provider := struct {
			FeatureProvider
			EventHandler
		}{
			NoopProvider{},
			eventingImpl,
		}

		if err := SetProvider(provider); err != nil {
			t.Fatal(err)
		}

		rsp := make(chan EventDetails, 3)
		callback := func(e EventDetails) {
			rsp <- e
		}

		AddHandler(ProviderError, &callback)
		AddHandler(ProviderStale, &callback)
		AddHandler(ProviderConfigChange, &callback)

		select {
		case <-rsp:
			t.Errorf("event must not emit for this handler")
		case <-time.After(200 * time.Millisecond):
			break
		}
	})

	t.Run("non-error handler does not run when provider error", func(t *testing.T) {
		t.Cleanup(resetSingleton)

		eventingImpl := &ProviderEventing{
			c: make(chan Event, 1),
		}

		provider := struct {
			FeatureProvider
			EventHandler
		}{
			NoopProvider{},
			eventingImpl,
		}

		if err := SetProviderAndWait(provider); err != nil {
			t.Fatal(err)
		}

		rsp := make(chan EventDetails, 3)
		callback := func(e EventDetails) {
			rsp <- e
		}

		AddHandler(ProviderReady, &callback)
		<-rsp // ignore first READY event which gets emitted after registration
		AddHandler(ProviderStale, &callback)
		AddHandler(ProviderConfigChange, &callback)

		// Emit error event from the provider
		eventingImpl.Invoke(Event{EventType: ProviderError})

		// assert client transitioned to ERROR
		eventually(t, func() bool {
			return NewDefaultClient().State() == ErrorState
		}, time.Second, time.Millisecond*100, "")

		select {
		case <-rsp:
			t.Errorf("event must not emit for this handler")
		case <-time.After(200 * time.Millisecond):
			break
		}
	})

	t.Run("non-stale handler does not run when provider stale", func(t *testing.T) {
		t.Cleanup(resetSingleton)

		eventingImpl := &ProviderEventing{
			c: make(chan Event, 1),
		}

		provider := struct {
			FeatureProvider
			EventHandler
		}{
			NoopProvider{},
			eventingImpl,
		}

		if err := SetProviderAndWait(provider); err != nil {
			t.Fatal(err)
		}

		rsp := make(chan EventDetails, 3)
		callback := func(e EventDetails) {
			rsp <- e
		}

		AddHandler(ProviderReady, &callback)
		<-rsp // ignore first READY event which gets emitted after registration
		AddHandler(ProviderError, &callback)
		AddHandler(ProviderConfigChange, &callback)

		// Emit stale event from the provider.
		eventingImpl.Invoke(Event{EventType: ProviderStale})

		// assert client transitioned to STALE
		eventually(t, func() bool {
			return NewDefaultClient().State() == StaleState
		}, time.Second, time.Millisecond*100, "")

		select {
		case <-rsp:
			t.Errorf("event must not emit for this handler")
		case <-time.After(200 * time.Millisecond):
			break
		}
	})

	t.Run("handler has run before registration returns", func(t *testing.T) {
		t.Cleanup(resetSingleton)

		eventingImpl := &ProviderEventing{
			c: make(chan Event, 1),
		}

		provider := struct {
			FeatureProvider
			EventHandler
		}{
			NoopProvider{},
			eventingImpl,
		}

		require.NoError(t, SetProviderAndWait(provider))

		var mu sync.Mutex
		var seen []string
		callback := func(e EventDetails) {
			mu.Lock()
			defer mu.Unlock()
			seen = append(seen, e.Message)
		}

		AddHandler(ProviderReady, &callback)

		// Running the handler on its own goroutine would leave this empty and
		// let a later event overtake the registration event.
		mu.Lock()
		require.Equal(t, []string{"provider is in ready state"}, seen)
		mu.Unlock()
	})
}

// non-spec bound validations

func TestEventHandler_multiSubs(t *testing.T) {
	t.Cleanup(resetSingleton)

	eventingImpl := &ProviderEventing{
		c: make(chan Event, 1),
	}

	eventingProvider := struct {
		FeatureProvider
		EventHandler
	}{
		NoopProvider{},
		eventingImpl,
	}

	eventingImplOther := &ProviderEventing{
		c: make(chan Event, 1),
	}

	eventingProvideOther := struct {
		FeatureProvider
		EventHandler
	}{
		NoopProvider{},
		eventingImplOther,
	}

	// register for default and named providers
	err := SetProvider(eventingProvider)
	if err != nil {
		t.Fatal(err)
	}

	err = SetNamedProvider("clientA", eventingProvideOther)
	if err != nil {
		t.Fatal(err)
	}

	err = SetNamedProvider("clientB", eventingProvideOther)
	if err != nil {
		t.Fatal(err)
	}

	// register global and scoped callbacks
	rspGlobal := make(chan EventDetails, 1)
	globalF := func(e EventDetails) {
		rspGlobal <- e
	}

	AddHandler(ProviderStale, &globalF)

	rspClientA := make(chan EventDetails, 1)
	callbackA := func(e EventDetails) {
		rspClientA <- e
	}

	clientA := NewClient("clientA")
	clientA.AddHandler(ProviderStale, &callbackA)

	rspClientB := make(chan EventDetails, 1)
	callbackB := func(e EventDetails) {
		rspClientB <- e
	}

	clientB := NewClient("clientB")
	clientB.AddHandler(ProviderStale, &callbackB)

	emitDone := make(chan any)
	eventCount := 5

	// invoke events
	go func() {
		for range eventCount {
			eventingImpl.Invoke(Event{
				ProviderName:         "provider",
				EventType:            ProviderStale,
				ProviderEventDetails: ProviderEventDetails{},
			})

			eventingImplOther.Invoke(Event{
				ProviderName:         "providerOther",
				EventType:            ProviderStale,
				ProviderEventDetails: ProviderEventDetails{},
			})

			time.Sleep(100 * time.Millisecond)
		}

		emitDone <- ""
	}()

	// make sure events are received and count them
	globalEvents := make(chan string, 10)
	done := make(chan struct{})
	t.Cleanup(func() {
		close(done)
	})

	go func() {
		for {
			select {
			case rsp := <-rspGlobal:
				globalEvents <- rsp.ProviderName
			case <-done:
				return
			}
		}
	}()

	clientAEvents := make(chan string, 10)
	go func() {
		for {
			select {
			case rsp := <-rspClientA:
				if rsp.ProviderName != "providerOther" {
					t.Errorf("incorrect event provider association, expected %s, got %s", "providerOther", rsp.ProviderName)
				}
				clientAEvents <- rsp.ProviderName
			case <-done:
				return
			}
		}
	}()

	clientBEvents := make(chan string, 10)
	go func() {
		for {
			select {
			case rsp := <-rspClientB:
				if rsp.ProviderName != "providerOther" {
					t.Errorf("incorrect event provider association, expected %s, got %s", "providerOther", rsp.ProviderName)
				}
				clientBEvents <- rsp.ProviderName
			case <-done:
				return
			}
		}
	}()

	select {
	case <-time.After(1 * time.Minute):
		t.Errorf("test timedout")
	case <-emitDone:
		break
	}

	if len(globalEvents) != eventCount*2 || len(clientAEvents) != eventCount || len(clientBEvents) != eventCount {
		t.Error("event counts does not match with emitted event count")
	}
}

func TestEventHandler_1ToNMapping(t *testing.T) {
	t.Run("provider eventing must be subscribed only once", func(t *testing.T) {
		eventingImpl := &ProviderEventing{
			c: make(chan Event, 1),
		}

		eventingProvider := struct {
			FeatureProvider
			EventHandler
		}{
			NoopProvider{},
			eventingImpl,
		}

		executor := newEventExecutor()
		defer executor.shutdown()

		executor.registerDefaultProvider(eventingProvider)

		if len(executor.activeSubscriptions) != 1 &&
			executor.activeSubscriptions[0].featureProvider != eventingProvider.FeatureProvider {
			t.Fatal("provider not added to active provider subscriptions")
		}

		executor.registerNamedEventingProvider("clientA", eventingProvider)

		executor.registerNamedEventingProvider("clientB", eventingProvider)

		if len(executor.activeSubscriptions) != 1 {
			t.Fatal("multiple provided in active subscriptions")
		}
	})

	t.Run("avoid unsubscribe from active providers - default and named", func(t *testing.T) {
		eventingProvider := struct {
			FeatureProvider
			EventHandler
		}{
			NoopProvider{},
			&ProviderEventing{
				c: make(chan Event, 1),
			},
		}

		executor := newEventExecutor()
		defer executor.shutdown()

		executor.registerDefaultProvider(eventingProvider)

		executor.registerNamedEventingProvider("clientA", eventingProvider)

		overridingProvider := struct {
			FeatureProvider
			EventHandler
		}{
			NoopProvider{},
			&ProviderEventing{
				c: make(chan Event, 1),
			},
		}

		executor.registerNamedEventingProvider("clientA", overridingProvider)

		if len(executor.activeSubscriptions) != 2 {
			t.Fatal("error with active provider subscriptions")
		}
	})

	t.Run("avoid unsubscribe from active providers - named only", func(t *testing.T) {
		eventingProvider := struct {
			FeatureProvider
			EventHandler
		}{
			NoopProvider{},
			&ProviderEventing{
				c: make(chan Event, 1),
			},
		}

		executor := newEventExecutor()
		defer executor.shutdown()

		executor.registerNamedEventingProvider("clientA", eventingProvider)

		executor.registerNamedEventingProvider("clientB", eventingProvider)

		overridingProvider := struct {
			FeatureProvider
			EventHandler
		}{
			NoopProvider{},
			&ProviderEventing{
				c: make(chan Event, 1),
			},
		}

		executor.registerNamedEventingProvider("clientA", overridingProvider)

		if len(executor.activeSubscriptions) != 2 {
			t.Fatal("error with active provider subscriptions")
		}
	})

	t.Run("unbound providers must be removed from active subscriptions", func(t *testing.T) {
		eventingProvider := struct {
			FeatureProvider
			EventHandler
		}{
			NoopProvider{},
			&ProviderEventing{
				c: make(chan Event, 1),
			},
		}

		executor := newEventExecutor()
		defer executor.shutdown()

		executor.registerNamedEventingProvider("clientA", eventingProvider)

		overridingProvider := struct {
			FeatureProvider
			EventHandler
		}{
			NoopProvider{},
			&ProviderEventing{
				c: make(chan Event, 1),
			},
		}

		executor.registerNamedEventingProvider("clientA", overridingProvider)

		if len(executor.activeSubscriptions) != 1 &&
			executor.activeSubscriptions[0].featureProvider != overridingProvider.FeatureProvider {
			t.Fatal("error with active provider subscriptions")
		}
	})
}

// Contract tests - registration & removal
func TestEventHandler_Registration(t *testing.T) {
	t.Run("API handlers", func(t *testing.T) {
		executor := newEventExecutor()
		defer executor.shutdown()

		// Add multiple - ProviderReady
		executor.AddHandler(ProviderReady, &h1)
		executor.AddHandler(ProviderReady, &h2)
		executor.AddHandler(ProviderReady, &h3)
		executor.AddHandler(ProviderReady, &h4)

		// Add multiple - ProviderError
		executor.AddHandler(ProviderError, &h2)
		executor.AddHandler(ProviderError, &h2)

		// Add single types
		executor.AddHandler(ProviderStale, &h3)
		executor.AddHandler(ProviderConfigChange, &h4)

		readyLen := len(executor.apiRegistry[ProviderReady])
		if readyLen != 4 {
			t.Errorf("expected %d events, but got %d", 4, readyLen)
		}

		errLen := len(executor.apiRegistry[ProviderError])
		if errLen != 2 {
			t.Errorf("expected %d events, but got %d", 2, errLen)
		}

		staleLen := len(executor.apiRegistry[ProviderStale])
		if staleLen != 1 {
			t.Errorf("expected %d events, but got %d", 1, staleLen)
		}

		cfgLen := len(executor.apiRegistry[ProviderConfigChange])
		if cfgLen != 1 {
			t.Errorf("expected %d events, but got %d", 1, cfgLen)
		}
	})

	t.Run("Client handlers", func(t *testing.T) {
		executor := newEventExecutor()
		defer executor.shutdown()

		// Add multiple - client a
		executor.AddClientHandler("a", ProviderReady, &h1)
		executor.AddClientHandler("a", ProviderReady, &h2)
		executor.AddClientHandler("a", ProviderReady, &h3)
		executor.AddClientHandler("a", ProviderReady, &h4)

		// Add single for rest of the client
		executor.AddClientHandler("b", ProviderError, &h2)
		executor.AddClientHandler("c", ProviderStale, &h3)
		executor.AddClientHandler("d", ProviderConfigChange, &h4)

		readyLen := len(executor.scopedRegistry["a"].callbacks[ProviderReady])
		if readyLen != 4 {
			t.Errorf("expected %d events in client a, but got %d", 4, readyLen)
		}

		errLen := len(executor.scopedRegistry["b"].callbacks[ProviderError])
		if errLen != 1 {
			t.Errorf("expected %d events in client b, but got %d", 1, errLen)
		}

		staleLen := len(executor.scopedRegistry["c"].callbacks[ProviderStale])
		if staleLen != 1 {
			t.Errorf("expected %d events in client c, but got %d", 1, staleLen)
		}

		cfgLen := len(executor.scopedRegistry["d"].callbacks[ProviderConfigChange])
		if cfgLen != 1 {
			t.Errorf("expected %d events in client d, but got %d", 1, cfgLen)
		}
	})
}

func TestEventHandler_APIRemoval(t *testing.T) {
	t.Run("API level removal", func(t *testing.T) {
		executor := newEventExecutor()
		defer executor.shutdown()

		// Add multiple - ProviderReady
		executor.AddHandler(ProviderReady, &h1)
		executor.AddHandler(ProviderReady, &h2)
		executor.AddHandler(ProviderReady, &h3)
		executor.AddHandler(ProviderReady, &h4)

		// Add single types
		executor.AddHandler(ProviderError, &h2)
		executor.AddHandler(ProviderStale, &h3)
		executor.AddHandler(ProviderConfigChange, &h4)

		// removal
		executor.RemoveHandler(ProviderReady, &h1)
		executor.RemoveHandler(ProviderError, &h2)
		executor.RemoveHandler(ProviderStale, &h3)
		executor.RemoveHandler(ProviderConfigChange, &h4)

		readyLen := len(executor.apiRegistry[ProviderReady])
		if readyLen != 3 {
			t.Errorf("expected %d events, but got %d", 3, readyLen)
		}

		if !slices.Contains(executor.apiRegistry[ProviderReady], EventCallback(&h2)) {
			t.Errorf("expected callback to be present")
		}

		if !slices.Contains(executor.apiRegistry[ProviderReady], EventCallback(&h3)) {
			t.Errorf("expected callback to be present")
		}

		if !slices.Contains(executor.apiRegistry[ProviderReady], EventCallback(&h4)) {
			t.Errorf("expected callback to be present")
		}

		errLen := len(executor.apiRegistry[ProviderError])
		if errLen != 0 {
			t.Errorf("expected %d events, but got %d", 0, errLen)
		}

		staleLen := len(executor.apiRegistry[ProviderStale])
		if staleLen != 0 {
			t.Errorf("expected %d events, but got %d", 0, staleLen)
		}

		cfgLen := len(executor.apiRegistry[ProviderConfigChange])
		if cfgLen != 0 {
			t.Errorf("expected %d events, but got %d", 0, cfgLen)
		}
	})

	t.Run("Client level removal", func(t *testing.T) {
		executor := newEventExecutor()
		defer executor.shutdown()

		// Add multiple - client a
		executor.AddClientHandler("a", ProviderReady, &h1)
		executor.AddClientHandler("a", ProviderReady, &h2)
		executor.AddClientHandler("a", ProviderReady, &h3)
		executor.AddClientHandler("a", ProviderReady, &h4)

		// Add single
		executor.AddClientHandler("b", ProviderError, &h2)
		executor.AddClientHandler("c", ProviderStale, &h3)
		executor.AddClientHandler("d", ProviderConfigChange, &h4)

		// removal
		executor.RemoveClientHandler("a", ProviderReady, &h1)
		executor.RemoveClientHandler("b", ProviderError, &h2)
		executor.RemoveClientHandler("c", ProviderStale, &h3)
		executor.RemoveClientHandler("d", ProviderConfigChange, &h4)

		readyLen := len(executor.scopedRegistry["a"].callbacks[ProviderReady])
		if readyLen != 3 {
			t.Errorf("expected %d events in client a, but got %d", 3, readyLen)
		}

		if !slices.Contains(executor.scopedRegistry["a"].callbacks[ProviderReady], EventCallback(&h2)) {
			t.Errorf("expected callback to be present")
		}

		if !slices.Contains(executor.scopedRegistry["a"].callbacks[ProviderReady], EventCallback(&h3)) {
			t.Errorf("expected callback to be present")
		}

		if !slices.Contains(executor.scopedRegistry["a"].callbacks[ProviderReady], EventCallback(&h4)) {
			t.Errorf("expected callback to be present")
		}

		errLen := len(executor.scopedRegistry["b"].callbacks[ProviderError])
		if errLen != 0 {
			t.Errorf("expected %d events in client b, but got %d", 0, errLen)
		}

		staleLen := len(executor.scopedRegistry["c"].callbacks[ProviderStale])
		if staleLen != 0 {
			t.Errorf("expected %d events in client c, but got %d", 0, staleLen)
		}

		cfgLen := len(executor.scopedRegistry["d"].callbacks[ProviderConfigChange])
		if cfgLen != 0 {
			t.Errorf("expected %d events in client d, but got %d", 0, cfgLen)
		}

		// removal referenced to non-existing clients does nothing & no panics
		executor.RemoveClientHandler("non-existing", ProviderReady, &h1)
		executor.RemoveClientHandler("b", ProviderReady, &h1)
	})

	t.Run("remove handlers that were not added", func(t *testing.T) {
		executor := newEventExecutor()
		defer executor.shutdown()

		// removal of non-added handlers shall not panic
		executor.RemoveHandler(ProviderReady, &h1)
		executor.RemoveClientHandler("a", ProviderReady, &h1)
	})
}

func TestEventHandler_ChannelClosure(t *testing.T) {
	eventingImpl := &ProviderEventing{
		c: make(chan Event, 1),
	}

	eventingProvider := struct {
		FeatureProvider
		EventHandler
	}{
		NoopProvider{},
		eventingImpl,
	}

	executor := newEventExecutor()
	defer executor.shutdown()

	executor.registerDefaultProvider(eventingProvider)
	require.Len(t, executor.activeSubscriptions, 1)

	var eventCount atomic.Int64
	callBack := func(e EventDetails) {
		eventCount.Add(1)
	}

	executor.AddHandler(ProviderReady, &callBack)
	// watch for empty events
	executor.AddHandler("", &callBack)
	eventingImpl.Invoke(Event{EventType: ProviderReady})

	require.Eventually(t, func() bool {
		return eventCount.Load() >= 1
	}, 100*time.Millisecond, 10*time.Millisecond, "event not received")

	initialCount := eventCount.Load()
	eventingImpl.Close()

	<-time.After(100 * time.Millisecond)

	afterCount := eventCount.Load()
	require.Equal(t, initialCount, afterCount, "goroutine processed events after channel closed - indicates channel closure not detected")
}

// Requirement 5.3.5: API and client handlers MUST observe the updated provider
// status when they fire. Regression test for the ordering bug where API-level
// handlers ran before e.states was written, so a handler that queried the
// client's State during a ProviderReady callback would still see NotReadyState
// (or, on a stale -> ready transition, the previous state).
func TestEventHandler_StateUpdatedBeforeHandlersRun(t *testing.T) {
	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	t.Run("API handler observes new state for default provider", func(t *testing.T) {
		executor := newEventExecutor()

		provider := NewMockFeatureProvider(ctrl)
		executor.registerDefaultProvider(provider)

		observed := make(chan State, 1)
		callback := func(EventDetails) {
			observed <- executor.State(defaultDomain)
		}
		executor.AddHandler(ProviderReady, &callback)

		executor.triggerEvent(Event{
			ProviderName: defaultDomain,
			EventType:    ProviderReady,
		}, provider)

		select {
		case got := <-observed:
			require.Equal(t, ReadyState, got,
				"API handler must see ReadyState (state must be written before handlers run)")
		case <-time.After(500 * time.Millisecond):
			t.Fatal("API handler did not run")
		}
	})

	t.Run("client handler observes new state for named provider", func(t *testing.T) {
		executor := newEventExecutor()

		defaultProvider := NewMockFeatureProvider(ctrl)
		namedProvider := NewMockFeatureProvider(ctrl)
		executor.registerDefaultProvider(defaultProvider)
		const domain = "domainA"

		executor.registerNamedEventingProvider(domain, namedProvider)

		observed := make(chan State, 1)
		callback := func(EventDetails) {
			observed <- executor.State(domain)
		}
		executor.AddClientHandler(domain, ProviderError, &callback)

		executor.triggerEvent(Event{
			ProviderName: domain,
			EventType:    ProviderError,
		}, namedProvider)

		select {
		case got := <-observed:
			require.Equal(t, ErrorState, got,
				"client handler must see ErrorState (state must be written before handlers run)")
		case <-time.After(500 * time.Millisecond):
			t.Fatal("client handler did not run")
		}
	})

	t.Run("transition from stale to ready: handler observes ready, not stale", func(t *testing.T) {
		executor := newEventExecutor()

		provider := NewMockFeatureProvider(ctrl)
		executor.registerDefaultProvider(provider)

		// Drive into stale first.
		executor.triggerEvent(Event{
			ProviderName: defaultDomain,
			EventType:    ProviderStale,
		}, provider)
		require.Equal(t, StaleState, executor.State(defaultDomain))

		observed := make(chan State, 1)
		callback := func(EventDetails) {
			observed <- executor.State(defaultDomain)
		}
		executor.AddHandler(ProviderReady, &callback)

		executor.triggerEvent(Event{
			ProviderName: defaultDomain,
			EventType:    ProviderReady,
		}, provider)

		select {
		case got := <-observed:
			require.Equal(t, ReadyState, got,
				"handler must see ReadyState after stale->ready transition, not the previous StaleState")
		case <-time.After(500 * time.Millisecond):
			t.Fatal("ready handler did not run")
		}
	})
}

// TestBasicShutdown verifies that the shutdown method stops goroutines
func TestBasicShutdown(t *testing.T) {
	// Create a new event executor
	exec := newEventExecutor()

	// Give it a moment to start
	time.Sleep(10 * time.Millisecond)

	// Shutdown should complete without hanging
	done := make(chan struct{})
	go func() {
		exec.shutdown()
		close(done)
	}()

	select {
	case <-done:
		// Success - shutdown completed
	case <-time.After(2 * time.Second):
		t.Fatal("shutdown() hung and did not complete within 2 seconds")
	}
}

// Requirement 5.3.5: configuration changes leave provider status unchanged.
func TestRequirement_5_3_5_ConfigurationChangePreservesState(t *testing.T) {
	for _, domain := range []string{defaultDomain, "named"} {
		for _, state := range []State{FatalState, ErrorState, StaleState, NotReadyState, ReadyState} {
			t.Run(domain+string(state), func(t *testing.T) {
				ctrl := gomock.NewController(t)
				provider := NewMockFeatureProvider(ctrl)
				executor := newEventExecutor()
				defer executor.shutdown()
				if domain == defaultDomain {
					executor.registerDefaultProvider(provider)
				} else {
					executor.registerNamedEventingProvider(domain, provider)
				}
				executor.states.Store(domain, state)
				observed := make(chan State, 1)
				callback := func(EventDetails) { observed <- executor.State(domain) }
				executor.AddHandler(ProviderConfigChange, &callback)
				executor.triggerEvent(Event{EventType: ProviderConfigChange}, provider)
				require.Equal(t, state, executor.State(domain))
				select {
				case got := <-observed:
					require.Equal(t, state, got)
				case <-time.After(time.Second):
					t.Fatal("handler did not run")
				}
				executor.triggerEvent(Event{EventType: ProviderReady}, provider)
				require.Equal(t, ReadyState, executor.State(domain))
			})
		}
	}
}
