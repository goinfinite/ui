package uiControl

import (
	"bytes"
	"context"
	"strings"
	"testing"

	uiToolset "github.com/goinfinite/ui/src/toolset"
)

func TestThumbRendersUpperOnlyBubbleRingClasses(t *testing.T) {
	var buffer bytes.Buffer
	renderErr := Thumb(
		RangeSliderSettings{},
		RangeSliderThumbSettings{
			ValueBubbleEnabled:       true,
			ValueBubbleRingColor:     "red-700",
			ValueBubbleRingThickness: uiToolset.RingThicknessLg,
		},
		true,
	).Render(context.Background(), &buffer)
	if renderErr != nil {
		t.Fatalf("ThumbRenderFailed: %v", renderErr)
	}
	renderedHtml := buffer.String()
	if !strings.Contains(renderedHtml, "ring-2 ring-red-700") {
		t.Errorf("RenderedUpperBubbleMissingRingClasses: %s", renderedHtml)
	}
}

func TestRangeSliderThumbAriaLabelExpression(testingHandle *testing.T) {
	testCases := []struct {
		name          string
		thumbSettings RangeSliderThumbSettings
		isUpper       bool
		expectedValue string
	}{
		{
			name:          "empty path yields no expression",
			thumbSettings: RangeSliderThumbSettings{AriaLabel: "Quantity"},
			expectedValue: "",
		},
		{
			name: "path falls back to the static label",
			thumbSettings: RangeSliderThumbSettings{
				AriaLabel:                "Quantity",
				AriaLabelOneWayStatePath: "quantityLabel",
			},
			expectedValue: `(quantityLabel) || "Quantity"`,
		},
		{
			name: "empty static label falls back to the default name",
			thumbSettings: RangeSliderThumbSettings{
				AriaLabelOneWayStatePath: "quantityLabel",
			},
			expectedValue: `(quantityLabel) || "Value"`,
		},
		{
			name: "upper thumb prefixes the fallback name",
			thumbSettings: RangeSliderThumbSettings{
				Label:                    "Quantity",
				AriaLabelOneWayStatePath: "quantityLabel",
			},
			isUpper:       true,
			expectedValue: `(quantityLabel) || "Upper Quantity"`,
		},
	}
	for _, testCase := range testCases {
		testingHandle.Run(testCase.name, func(subtestHandle *testing.T) {
			actualValue := (RangeSliderSettings{}).resolveThumbAriaLabelExpression(
				testCase.thumbSettings, testCase.isUpper,
			)
			if actualValue != testCase.expectedValue {
				subtestHandle.Errorf(
					"AriaLabelExpressionMismatch: got %q, want %q",
					actualValue, testCase.expectedValue,
				)
			}
		})
	}
}

func TestRangeSliderRendersTrackTickLabels(testingHandle *testing.T) {
	var buffer bytes.Buffer
	renderErr := RangeSlider(RangeSliderSettings{
		ThumbValueTwoWayStatePath: "quota",
		TrackStartValue:           "0",
		TrackEndValue:             "100",
		Track: RangeSliderTrackSettings{
			TicksEnabled: true,
			TickStep:     "10",
			TickLabels: []RangeSliderTrackTickLabelSettings{
				{Value: "10", Label: "small apps"},
				{Value: "50", Label: "big apps"},
				{Value: "100", Label: "heavy apps"},
			},
		},
	}).Render(context.Background(), &buffer)
	if renderErr != nil {
		testingHandle.Fatalf("RangeSliderRenderFailed: %v", renderErr)
	}
	renderedHtml := buffer.String()
	for _, expectedFragment := range []string{
		`data-ui-range-slider-track-tick-label`,
		`small apps`,
		`big apps`,
		`heavy apps`,
		`Number(&#34;10&#34;) - Number(trackStartValue)`,
	} {
		if !strings.Contains(renderedHtml, expectedFragment) {
			testingHandle.Errorf("RenderedHtmlMissingFragment: %q", expectedFragment)
		}
	}
}

func TestRangeSliderTickLabelOffsetAccountsForBottomContent(testingHandle *testing.T) {
	testCases := []struct {
		name                string
		settings            RangeSliderSettings
		expectedOffsetRem   float64
		expectedOffsetClass string
	}{
		{
			name: "no bottom content uses default offset",
			settings: RangeSliderSettings{
				Track: RangeSliderTrackSettings{
					TickLabels: []RangeSliderTrackTickLabelSettings{{Value: "50", Label: "half"}},
				},
			},
			expectedOffsetRem:   0.375,
			expectedOffsetClass: "top-full mt-1.5",
		},
		{
			name: "bottom bounds label with icon clears the icon",
			settings: RangeSliderSettings{
				Size: RangeSliderSizeXl,
				Track: RangeSliderTrackSettings{
					StartValueLabelEnabled:  true,
					StartValueLabelPosition: RangeSliderTrackValueLabelPositionBottom,
					StartValueLabelIcon:     "ph-arrow-left",
					TickLabels:              []RangeSliderTrackTickLabelSettings{{Value: "0", Label: "start"}},
				},
			},
			expectedOffsetRem:   2.25,
			expectedOffsetClass: "top-full mt-[2.25rem]",
		},
		{
			name: "bottom value bubble clears the bubble",
			settings: RangeSliderSettings{
				Size: RangeSliderSizeMd,
				Thumb: RangeSliderThumbSettings{
					ValueBubbleEnabled:  true,
					ValueBubblePosition: RangeSliderThumbValueBubblePositionBottom,
				},
				Track: RangeSliderTrackSettings{
					TickLabels: []RangeSliderTrackTickLabelSettings{{Value: "50", Label: "half"}},
				},
			},
			expectedOffsetRem:   2.5,
			expectedOffsetClass: "top-full mt-[2.5rem]",
		},
	}
	for _, testCase := range testCases {
		testingHandle.Run(testCase.name, func(testingHandle *testing.T) {
			actualOffset := rangeSliderBottomTickLabelOffsetRemResolver(testCase.settings)
			if actualOffset != testCase.expectedOffsetRem {
				testingHandle.Errorf(
					"TickLabelOffsetMismatch: got %v, want %v",
					actualOffset, testCase.expectedOffsetRem,
				)
			}
			var buffer bytes.Buffer
			renderErr := RangeSlider(testCase.settings).Render(context.Background(), &buffer)
			if renderErr != nil {
				testingHandle.Fatalf("RangeSliderRenderFailed: %v", renderErr)
			}
			if !strings.Contains(buffer.String(), testCase.expectedOffsetClass) {
				testingHandle.Errorf(
					"RenderedHtmlMissingOffsetClass: %q",
					testCase.expectedOffsetClass,
				)
			}
		})
	}
}
