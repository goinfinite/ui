package uiForm

import (
	"bytes"
	"context"
	"strings"
	"testing"

	uiControl "github.com/goinfinite/ui/src/control"
)

func TestNumberRangeInputFieldRendersLabelStatePath(testingHandle *testing.T) {
	var buffer bytes.Buffer
	renderErr := NumberRangeInputField(NumberRangeInputFieldSettings{
		InputName:            "quantity",
		Label:                "Quantity",
		LabelOneWayStatePath: "quantityLabel",
		TwoWayStatePath:      "quantityValue",
	}).Render(context.Background(), &buffer)
	if renderErr != nil {
		testingHandle.Fatalf("NumberRangeInputFieldRenderFailed: %v", renderErr)
	}
	renderedHtml := buffer.String()
	for _, expectedFragment := range []string{
		`x-text="quantityLabel"`,
		`:aria-label="(quantityLabel) || &#34;Quantity&#34;"`,
		`:placeholder="(quantityLabel) || &#34;Quantity&#34;"`,
		"Quantity",
	} {
		if !strings.Contains(renderedHtml, expectedFragment) {
			testingHandle.Errorf("RenderedHtmlMissingFragment: %q", expectedFragment)
		}
	}
	ariaLabelExpression := `:aria-label="(quantityLabel) || &#34;Quantity&#34;"`
	actualAriaLabelCount := strings.Count(renderedHtml, ariaLabelExpression)
	if actualAriaLabelCount < 2 {
		testingHandle.Errorf(
			"RenderedHtmlAriaLabelCount = %d, want at least 2",
			actualAriaLabelCount,
		)
	}
}

func TestNumberRangeInputFieldBoundsResolvers(testingHandle *testing.T) {
	settings := NumberRangeInputFieldSettings{
		Min:       "10",
		Max:       "400",
		Step:      "10",
		InputMin:  "0",
		InputMax:  "256",
		InputStep: "0.5",
	}
	sliderBounds := settings.boundsResolver()
	if sliderBounds != (numberRangeBounds{Min: "10", Max: "400", Step: "10"}) {
		testingHandle.Errorf("SliderBoundsMismatch: got %+v", sliderBounds)
	}
	inputBounds := settings.inputBoundsResolver()
	if inputBounds != (numberRangeBounds{Min: "0", Max: "256", Step: "0.5"}) {
		testingHandle.Errorf("InputBoundsMismatch: got %+v", inputBounds)
	}

	fallbackSettings := NumberRangeInputFieldSettings{
		Min: "10", Max: "400", Step: "10",
	}
	if fallbackBounds := fallbackSettings.inputBoundsResolver(); fallbackBounds != (numberRangeBounds{Min: "10", Max: "400", Step: "10"}) {
		testingHandle.Errorf("InputBoundsFallbackMismatch: got %+v", fallbackBounds)
	}
}

func TestNumberRangeInputFieldStatePathResolvers(testingHandle *testing.T) {
	sharedSettings := NumberRangeInputFieldSettings{TwoWayStatePath: "quota"}
	if sharedSettings.inputStatePathResolver() != "quota" ||
		sharedSettings.sliderStatePathResolver() != "quota" {
		testingHandle.Error("SharedStatePathFallbackMismatch")
	}
	splitSettings := NumberRangeInputFieldSettings{
		TwoWayStatePath:       "quota",
		InputTwoWayStatePath:  "quotaInput",
		SliderTwoWayStatePath: "quotaSlider",
	}
	if splitSettings.inputStatePathResolver() != "quotaInput" {
		testingHandle.Errorf("InputStatePathMismatch: %q", splitSettings.inputStatePathResolver())
	}
	if splitSettings.sliderStatePathResolver() != "quotaSlider" {
		testingHandle.Errorf("SliderStatePathMismatch: %q", splitSettings.sliderStatePathResolver())
	}
}

func TestNumberRangeInputFieldRendersSeparateBoundsAndLiveSync(testingHandle *testing.T) {
	var buffer bytes.Buffer
	renderErr := NumberRangeInputField(NumberRangeInputFieldSettings{
		InputName:               "cpuQuota",
		Label:                   "CPU Quota",
		TwoWayStatePath:         "cpuQuota",
		Min:                     "0",
		Max:                     "128",
		Step:                    "0.5",
		InputMin:                "0",
		InputMax:                "256",
		InputStep:               "1",
		InputTwoWayStatePath:    "cpuQuotaInput",
		SliderTwoWayStatePath:   "cpuQuotaSlider",
		ShouldSyncSliderOnInput: true,
		Track: uiControl.RangeSliderTrackSettings{
			TicksEnabled: true,
			TickStep:     "10",
			TickLabels: []uiControl.RangeSliderTrackTickLabelSettings{
				{Value: "10", Label: "small apps"},
				{Value: "50", Label: "big apps"},
				{Value: "100", Label: "heavy apps"},
			},
		},
	}).Render(context.Background(), &buffer)
	if renderErr != nil {
		testingHandle.Fatalf("NumberRangeInputFieldRenderFailed: %v", renderErr)
	}
	renderedHtml := buffer.String()
	for _, expectedFragment := range []string{
		"numberRangeInputField(&#34;0&#34;,&#34;256&#34;,&#34;1&#34;,&#34;0&#34;,&#34;128&#34;,&#34;0.5&#34;,&#34;cpuQuotaInput&#34;,&#34;cpuQuotaSlider&#34;,true)",
		`x-effect="syncNumberRangeInputFromPath(cpuQuotaInput)"`,
		`x-data="numberRangeInputField(&#34;0&#34;,&#34;256&#34;,&#34;1&#34;,&#34;0&#34;,&#34;128&#34;,&#34;0.5&#34;,&#34;cpuQuotaInput&#34;,&#34;cpuQuotaSlider&#34;,true)"`,
		`@change="cpuQuotaInput = commitNumberRangeTypedValue(cpuQuotaInput)"`,
		`@input="syncNumberRangeSliderFromTypedValue()"`,
		`min="0"`,
		`max="256"`,
		`step="1"`,
		`small apps`,
		`big apps`,
		`heavy apps`,
	} {
		if !strings.Contains(renderedHtml, expectedFragment) {
			testingHandle.Errorf("RenderedHtmlMissingFragment: %q", expectedFragment)
		}
	}
}
