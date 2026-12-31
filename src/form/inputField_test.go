package uiForm

import (
	"bytes"
	"context"
	"strings"
	"testing"

	uiToolset "github.com/goinfinite/ui/src/toolset"
)

func TestInputFieldRendersDefaultBorderRadius(testingHandle *testing.T) {
	testingHandle.Cleanup(func() {
		uiToolset.SetDefaultBorderRadius("")
	})
	uiToolset.SetDefaultBorderRadius(uiToolset.BorderRadiusXl)
	var buffer bytes.Buffer
	renderErr := InputField(InputFieldSettings{
		InputType:       InputTypeText,
		InputName:       "name",
		Label:           "Name",
		AffixLeftValue:  "https://",
		AffixRightValue: ".com",
	}).Render(context.Background(), &buffer)
	if renderErr != nil {
		testingHandle.Fatalf("InputFieldRenderFailed: %v", renderErr)
	}
	renderedHtml := buffer.String()
	for _, expectedFragment := range []string{
		"min-w-0 rounded-xl border",
		"rounded-l-xl border-r",
		"rounded-r-xl border-l",
	} {
		if !strings.Contains(renderedHtml, expectedFragment) {
			testingHandle.Errorf("RenderedHtmlMissingFragment: %q", expectedFragment)
		}
	}
}

func TestInputFieldRendersHintTooltipSizeClasses(t *testing.T) {
	var buffer bytes.Buffer
	renderErr := InputField(InputFieldSettings{
		InputType:                        InputTypeText,
		InputName:                        "name",
		Label:                            "Name",
		HintValue:                        "This is a helpful hint.",
		HintDisplay:                      InputHintDisplayTooltip,
		HintDisplayTooltipMinWidthClass:  "min-w-40",
		HintDisplayTooltipMaxWidthClass:  "max-w-80",
		HintDisplayTooltipMinHeightClass: "min-h-12",
		HintDisplayTooltipMaxHeightClass: "max-h-64",
	}).Render(context.Background(), &buffer)
	if renderErr != nil {
		t.Fatalf("InputFieldRenderFailed: %v", renderErr)
	}
	renderedHtml := buffer.String()
	for _, expectedClass := range []string{"min-w-40", "max-w-80", "min-h-12", "max-h-64"} {
		if !strings.Contains(renderedHtml, expectedClass) {
			t.Errorf("RenderedHtmlMissingTooltipClass(%q)", expectedClass)
		}
	}
}

func TestInputFieldRendersPlaceholderStyling(t *testing.T) {
	var buffer bytes.Buffer
	renderErr := InputField(InputFieldSettings{
		InputType: InputTypeText,
		InputName: "name",
		Label:     "Name",
	}).Render(context.Background(), &buffer)
	if renderErr != nil {
		t.Fatalf("InputFieldRenderFailed: %v", renderErr)
	}
	renderedHtml := buffer.String()
	for _, expectedClass := range []string{
		"placeholder:text-neutral-50", "placeholder:opacity-80",
	} {
		if !strings.Contains(renderedHtml, expectedClass) {
			t.Errorf("RenderedHtmlMissingPlaceholderClass(%q)", expectedClass)
		}
	}
}

func TestInputFieldRendersAutofillStyling(testingHandle *testing.T) {
	var buffer bytes.Buffer
	renderErr := InputField(InputFieldSettings{
		InputType: InputTypeText,
		InputName: "name",
		Label:     "Name",
	}).Render(context.Background(), &buffer)
	if renderErr != nil {
		testingHandle.Fatalf("InputFieldRenderFailed: %v", renderErr)
	}
	renderedHtml := buffer.String()
	for _, expectedFragment := range []string{
		`class="[color-scheme:dark] `,
		`autofill:[-webkit-text-fill-color:#f5f5f5]`,
		`autofill:[caret-color:#f5f5f5]`,
	} {
		if !strings.Contains(renderedHtml, expectedFragment) {
			testingHandle.Errorf("RenderedHtmlMissingFragment: %q", expectedFragment)
		}
	}
}

func TestInputFieldRendersAutofillStateSyncBinding(testingHandle *testing.T) {
	var buffer bytes.Buffer
	renderErr := InputField(InputFieldSettings{
		InputType:       InputTypeText,
		InputName:       "email",
		Label:           "Email",
		TwoWayStatePath: "email",
	}).Render(context.Background(), &buffer)
	if renderErr != nil {
		testingHandle.Fatalf("InputFieldRenderFailed: %v", renderErr)
	}
	renderedHtml := buffer.String()
	for _, expectedFragment := range []string{
		`@keyframes ` + inputFieldAutofillSyncAnimationName,
		`.` + inputFieldAutofillSyncClassName + `:-webkit-autofill`,
		`.` + inputFieldAutofillSyncClassName + `:autofill`,
		`@animationstart=`,
		inputFieldAutofillSyncAnimationName,
		`dispatchEvent(new Event('input', { bubbles: true }))`,
		` ` + inputFieldAutofillSyncClassName + `"`,
	} {
		if !strings.Contains(renderedHtml, expectedFragment) {
			testingHandle.Errorf("RenderedHtmlMissingFragment: %q", expectedFragment)
		}
	}
}

func TestInputFieldOmitsAutofillStateSyncWithoutStatePath(
	testingHandle *testing.T,
) {
	var buffer bytes.Buffer
	renderErr := InputField(InputFieldSettings{
		InputType: InputTypeText,
		InputName: "email",
		Label:     "Email",
	}).Render(context.Background(), &buffer)
	if renderErr != nil {
		testingHandle.Fatalf("InputFieldRenderFailed: %v", renderErr)
	}
	renderedHtml := buffer.String()
	for _, unexpectedFragment := range []string{
		inputFieldAutofillSyncAnimationName,
		inputFieldAutofillSyncClassName,
		`@animationstart=`,
	} {
		if strings.Contains(renderedHtml, unexpectedFragment) {
			testingHandle.Errorf("RenderedHtmlContainsFragment: %q", unexpectedFragment)
		}
	}
}

func TestInputFieldRendersInvalidStateBinding(t *testing.T) {
	var buffer bytes.Buffer
	renderErr := InputField(InputFieldSettings{
		InputType:                InputTypeText,
		InputName:                "name",
		Label:                    "Name",
		TwoWayStatePath:          "fieldValue",
		IsInvalidOneWayStatePath: "fieldIsInvalid",
	}).Render(context.Background(), &buffer)
	if renderErr != nil {
		t.Fatalf("InputFieldRenderFailed: %v", renderErr)
	}
	renderedHtml := buffer.String()
	expectedFragments := []string{
		`:class="{&#39;mt-0&#39;: (fieldValue === &#39;&#39; || fieldValue === null || fieldValue === undefined), &#39;!border-red-500&#39;: fieldIsInvalid}"`,
		`:aria-invalid="fieldIsInvalid"`,
	}
	for _, expectedFragment := range expectedFragments {
		if !strings.Contains(renderedHtml, expectedFragment) {
			t.Errorf("RenderedHtmlMissingFragment: %q", expectedFragment)
		}
	}
}

func TestInputFieldRendersLabelStatePath(testingHandle *testing.T) {
	var buffer bytes.Buffer
	renderErr := InputField(InputFieldSettings{
		InputType:            InputTypeText,
		InputName:            "name",
		Label:                "Name",
		LabelOneWayStatePath: "fieldLabel",
	}).Render(context.Background(), &buffer)
	if renderErr != nil {
		testingHandle.Fatalf("InputFieldRenderFailed: %v", renderErr)
	}
	renderedHtml := buffer.String()
	for _, expectedFragment := range []string{
		`x-text="fieldLabel"`,
		`aria-label="Name"`,
		`:aria-label="(fieldLabel) || &#34;Name&#34;"`,
		`placeholder="Name"`,
		`:placeholder="(fieldLabel) || &#34;Name&#34;"`,
	} {
		if !strings.Contains(renderedHtml, expectedFragment) {
			testingHandle.Errorf("RenderedHtmlMissingFragment: %q", expectedFragment)
		}
	}
}

func TestInputFieldRendersExplicitEmptyValueChecks(testingHandle *testing.T) {
	var buffer bytes.Buffer
	renderErr := InputField(InputFieldSettings{
		InputType:       InputTypeNumber,
		InputName:       "memory",
		Label:           "RAM Memory (GiB)",
		TwoWayStatePath: "memoryValue",
		AffixLeftValue:  "left",
		AffixRightValue: "right",
		IconLeft:        "ph-search",
	}).Render(context.Background(), &buffer)
	if renderErr != nil {
		testingHandle.Fatalf("InputFieldRenderFailed: %v", renderErr)
	}
	renderedHtml := buffer.String()
	emptyExpression := `(memoryValue === &#39;&#39; || memoryValue === null || memoryValue === undefined)`
	expectedFragments := []string{
		`:class="{&#39;mt-0&#39;: ` + emptyExpression + `}"`,
		`:class="` + emptyExpression + ` &amp;&amp; &#39;hidden&#39;"`,
		`:class="` + emptyExpression + ` &amp;&amp; &#39;pt-1.5&#39;"`,
		`:class="!` + emptyExpression + ` &amp;&amp; &#39;-mt-1.5&#39;"`,
		`:class="!` + emptyExpression + ` &amp;&amp; &#34;-mt-[calc(0.75rem/2-1px)]&#34;"`,
	}
	for _, expectedFragment := range expectedFragments {
		if !strings.Contains(renderedHtml, expectedFragment) {
			testingHandle.Errorf("RenderedHtmlMissingFragment: %q", expectedFragment)
		}
	}
	if strings.Contains(renderedHtml, "!memoryValue") {
		testingHandle.Error("RenderedHtmlMustNotUseTruthinessForEmptyState")
	}
}

func TestInputFieldSizeTokensResolver(t *testing.T) {
	testCases := []struct {
		name           string
		size           string
		expectedTokens inputFieldSizeTokens
	}{
		{
			name: "xs",
			size: InputFieldSizeXs,
			expectedTokens: inputFieldSizeTokens{
				AffixPadding:   "p-1",
				InputPadding:   "p-1 pt-0",
				LeftPadding:    "pl-1",
				LabelOffset:    "0.5",
				LabelOffsetRem: 0.125,
				LegendBand:     "1.15",
				LegendTextSize: "text-[0.625rem]",
				TextSize:       "text-xs",
			},
		},
		{
			name: "sm",
			size: InputFieldSizeSm,
			expectedTokens: inputFieldSizeTokens{
				AffixPadding:   "p-1.5",
				InputPadding:   "p-1.5 pt-0",
				LeftPadding:    "pl-1.5",
				LabelOffset:    "1",
				LabelOffsetRem: 0.25,
				LegendBand:     "1.15",
				LegendTextSize: "text-[0.625rem]",
				TextSize:       "text-xs",
			},
		},
		{
			name: "lg",
			size: InputFieldSizeLg,
			expectedTokens: inputFieldSizeTokens{
				AffixPadding:   "p-2",
				InputPadding:   "p-2 pt-0",
				LeftPadding:    "pl-2",
				LabelOffset:    "2",
				LabelOffsetRem: 0.5,
				LegendBand:     "1.65",
				LegendTextSize: "text-sm",
				TextSize:       "text-base",
			},
		},
		{
			name: "xl",
			size: InputFieldSizeXl,
			expectedTokens: inputFieldSizeTokens{
				AffixPadding:   "p-2.5",
				InputPadding:   "p-2.5 pt-0",
				LeftPadding:    "pl-2.5",
				LabelOffset:    "2.5",
				LabelOffsetRem: 0.625,
				LegendBand:     "1.65",
				LegendTextSize: "text-base",
				TextSize:       "text-lg",
			},
		},
		{
			name: "default",
			size: "",
			expectedTokens: inputFieldSizeTokens{
				AffixPadding:   "p-1.5",
				InputPadding:   "p-1.5 pt-0",
				LeftPadding:    "pl-1.5",
				LabelOffset:    "1.5",
				LabelOffsetRem: 0.375,
				LegendBand:     "1.4",
				LegendTextSize: "text-xs",
				TextSize:       "text-sm",
			},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			actualTokens := inputFieldSizeTokensResolver(testCase.size)
			if actualTokens != testCase.expectedTokens {
				t.Errorf(
					"SizeTokensMismatch(%q): got %+v, want %+v",
					testCase.size, actualTokens, testCase.expectedTokens,
				)
			}
		})
	}
}
