package e2e_test

import (
	"github.com/open-feature/go-sdk/openfeature"
	"github.com/open-feature/go-sdk/openfeature/memprovider"
)

// ctxFunction is a context based evaluation callback
var ctxFunction = func(this memprovider.InMemoryFlag, flatCtx openfeature.FlattenedContext) (
	any, openfeature.ProviderResolutionDetail,
) {
	defaultValue := this.Variants[this.DefaultVariant]
	defaultResolution := openfeature.ProviderResolutionDetail{
		Reason:  openfeature.DefaultReason,
		Variant: this.DefaultVariant,
	}

	expects := openfeature.FlattenedContext{
		"fn":       "Sulisław",
		"ln":       "Świętopełk",
		"age":      int64(29),
		"customer": false,
	}

	for k, v := range expects {
		if v != flatCtx[k] {
			return defaultValue, defaultResolution
		}
	}

	return this.Variants["internal"], openfeature.ProviderResolutionDetail{
		Reason:  openfeature.TargetingMatchReason,
		Variant: "internal",
	}
}

// targetedZeroEvaluator resolves any flag to its zero variant only when the
// email matches the targeting rule, otherwise falls back to the default with
// the DEFAULT reason.
var targetedZeroEvaluator = func(this memprovider.InMemoryFlag, flatCtx openfeature.FlattenedContext) (
	any, openfeature.ProviderResolutionDetail,
) {
	if email, ok := flatCtx["email"].(string); ok && email == "ballmer@macrosoft.com" {
		return this.Variants["zero"], openfeature.ProviderResolutionDetail{
			Reason:  openfeature.TargetingMatchReason,
			Variant: "zero",
		}
	}
	return this.Variants[this.DefaultVariant], openfeature.ProviderResolutionDetail{
		Reason:  openfeature.DefaultReason,
		Variant: this.DefaultVariant,
	}
}

var complexTargetingEvaluator = func(this memprovider.InMemoryFlag, flatCtx openfeature.FlattenedContext) (
	any, openfeature.ProviderResolutionDetail,
) {
	defaultResolution := openfeature.ProviderResolutionDetail{
		Reason:  openfeature.DefaultReason,
		Variant: this.DefaultVariant,
	}
	email, _ := flatCtx["email"].(string)
	customer, ok := flatCtx["customer"].(bool)
	if email != "ballmer@macrosoft.com" || !ok || customer {
		return this.Variants[this.DefaultVariant], defaultResolution
	}
	var age int64
	switch v := flatCtx["age"].(type) {
	case int64:
		age = v
	case int:
		age = int64(v)
	case float64:
		age = int64(v)
	default:
		return this.Variants[this.DefaultVariant], defaultResolution
	}
	if age <= 10 {
		return this.Variants[this.DefaultVariant], defaultResolution
	}
	return this.Variants["internal"], openfeature.ProviderResolutionDetail{
		Reason:  openfeature.TargetingMatchReason,
		Variant: "internal",
	}
}

var objectTemplate = map[string]any{
	"showImages":    true,
	"title":         "Check out these pics!",
	"imagesPerPage": 100,
}

var memoryFlags = map[string]memprovider.InMemoryFlag{
	"boolean-flag": {
		Key:            "boolean-flag",
		State:          memprovider.Enabled,
		DefaultVariant: "on",
		Variants: map[string]any{
			"on":  true,
			"off": false,
		},
		ContextEvaluator: nil,
	},
	"string-flag": {
		Key:            "string-flag",
		State:          memprovider.Enabled,
		DefaultVariant: "greeting",
		Variants: map[string]any{
			"greeting": "hi",
			"parting":  "bye",
		},
		ContextEvaluator: nil,
	},
	"integer-flag": {
		Key:            "integer-flag",
		State:          memprovider.Enabled,
		DefaultVariant: "ten",
		Variants: map[string]any{
			"one": 1,
			"ten": 10,
		},
		ContextEvaluator: nil,
	},
	"float-flag": {
		Key:            "float-flag",
		State:          memprovider.Enabled,
		DefaultVariant: "half",
		Variants: map[string]any{
			"tenth": 0.1,
			"half":  0.5,
		},
		ContextEvaluator: nil,
	},
	"object-flag": {
		Key:            "object-flag",
		State:          memprovider.Enabled,
		DefaultVariant: "template",
		Variants: map[string]any{
			"empty": map[string]any{},
			"template": map[string]any{
				"showImages":    true,
				"title":         "Check out these pics!",
				"imagesPerPage": 100,
			},
		},
		ContextEvaluator: nil,
	},
	"wrong-flag": {
		Key:            "wrong-flag",
		State:          memprovider.Enabled,
		DefaultVariant: "one",
		Variants: map[string]any{
			"one": "uno",
			"two": "dos",
		},
		ContextEvaluator: nil,
	},
	"context-aware": {
		Key:            "context-aware",
		State:          memprovider.Enabled,
		DefaultVariant: "external",
		Variants: map[string]any{
			"internal": "INTERNAL",
			"external": "EXTERNAL",
		},
		ContextEvaluator: &ctxFunction,
	},
	"metadata-flag": (memprovider.InMemoryFlag{
		Key:            "metadata-flag",
		State:          memprovider.Enabled,
		DefaultVariant: "on",
		Variants: map[string]any{
			"on":  true,
			"off": false,
		},
	}).WithFlagMetadata(openfeature.FlagMetadata{
		"string":  "1.0.2",
		"integer": int64(2),
		"boolean": true,
		"float":   0.1,
	}),
	"boolean-zero-flag": {
		Key:            "boolean-zero-flag",
		State:          memprovider.Enabled,
		DefaultVariant: "zero",
		Variants: map[string]any{
			"zero":     false,
			"non-zero": true,
		},
	},
	"string-zero-flag": {
		Key:            "string-zero-flag",
		State:          memprovider.Enabled,
		DefaultVariant: "zero",
		Variants: map[string]any{
			"zero":     "",
			"non-zero": "str",
		},
	},
	"integer-zero-flag": {
		Key:            "integer-zero-flag",
		State:          memprovider.Enabled,
		DefaultVariant: "zero",
		Variants: map[string]any{
			"zero":     0,
			"non-zero": 1,
		},
	},
	"float-zero-flag": {
		Key:            "float-zero-flag",
		State:          memprovider.Enabled,
		DefaultVariant: "zero",
		Variants: map[string]any{
			"zero":     0.0,
			"non-zero": 1.0,
		},
	},
	"object-zero-flag": {
		Key:            "object-zero-flag",
		State:          memprovider.Enabled,
		DefaultVariant: "zero",
		Variants: map[string]any{
			"zero":     map[string]any{},
			"non-zero": objectTemplate,
		},
	},
	"boolean-targeted-zero-flag": {
		Key:            "boolean-targeted-zero-flag",
		State:          memprovider.Enabled,
		DefaultVariant: "zero",
		Variants: map[string]any{
			"zero":     false,
			"non-zero": true,
		},
		ContextEvaluator: &targetedZeroEvaluator,
	},
	"string-targeted-zero-flag": {
		Key:            "string-targeted-zero-flag",
		State:          memprovider.Enabled,
		DefaultVariant: "zero",
		Variants: map[string]any{
			"zero":     "",
			"non-zero": "str",
		},
		ContextEvaluator: &targetedZeroEvaluator,
	},
	"integer-targeted-zero-flag": {
		Key:            "integer-targeted-zero-flag",
		State:          memprovider.Enabled,
		DefaultVariant: "zero",
		Variants: map[string]any{
			"zero":     0,
			"non-zero": 1,
		},
		ContextEvaluator: &targetedZeroEvaluator,
	},
	"float-targeted-zero-flag": {
		Key:            "float-targeted-zero-flag",
		State:          memprovider.Enabled,
		DefaultVariant: "zero",
		Variants: map[string]any{
			"zero":     0.0,
			"non-zero": 1.0,
		},
		ContextEvaluator: &targetedZeroEvaluator,
	},
	"object-targeted-zero-flag": {
		Key:            "object-targeted-zero-flag",
		State:          memprovider.Enabled,
		DefaultVariant: "zero",
		Variants: map[string]any{
			"zero":     map[string]any{},
			"non-zero": objectTemplate,
		},
		ContextEvaluator: &targetedZeroEvaluator,
	},
	"complex-targeted": {
		Key:            "complex-targeted",
		State:          memprovider.Enabled,
		DefaultVariant: "external",
		Variants: map[string]any{
			"internal": "INTERNAL",
			"external": "EXTERNAL",
		},
		ContextEvaluator: &complexTargetingEvaluator,
	},
	"boolean-disabled-flag": {
		Key:            "boolean-disabled-flag",
		State:          memprovider.Disabled,
		DefaultVariant: "on",
		Variants:       map[string]any{"on": true, "off": false},
	},
	"string-disabled-flag": {
		Key:            "string-disabled-flag",
		State:          memprovider.Disabled,
		DefaultVariant: "greeting",
		Variants:       map[string]any{"greeting": "hi", "parting": "bye"},
	},
	"integer-disabled-flag": {
		Key:            "integer-disabled-flag",
		State:          memprovider.Disabled,
		DefaultVariant: "ten",
		Variants:       map[string]any{"one": 1, "ten": 10},
	},
	"float-disabled-flag": {
		Key:            "float-disabled-flag",
		State:          memprovider.Disabled,
		DefaultVariant: "half",
		Variants:       map[string]any{"tenth": 0.1, "half": 0.5},
	},
	"object-disabled-flag": {
		Key:            "object-disabled-flag",
		State:          memprovider.Disabled,
		DefaultVariant: "template",
		Variants: map[string]any{
			"empty":    map[string]any{},
			"template": objectTemplate,
		},
	},
}
