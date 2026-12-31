package uiControl

import (
	"bytes"
	"context"
	"math"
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
	} {
		if !strings.Contains(renderedHtml, expectedFragment) {
			testingHandle.Errorf("RenderedHtmlMissingFragment: %q", expectedFragment)
		}
	}
}

func TestRangeSliderVerticalLayoutResolver(testingHandle *testing.T) {
	testCases := []struct {
		name           string
		settings       RangeSliderSettings
		expectedLayout RangeSliderVerticalLayout
	}{
		{
			name:     "default slider uses its minimum height",
			settings: RangeSliderSettings{Size: RangeSliderSizeMd},
			expectedLayout: RangeSliderVerticalLayout{
				RootHeightRem:              1.5,
				TrackCenterRem:             0.75,
				TrackHeightRem:             0.375,
				BottomContentBelowTrackRem: 0,
			},
		},
		{
			name: "unset inline bounds labels join the content box with tick labels",
			settings: RangeSliderSettings{
				Size: RangeSliderSizeMd,
				Track: RangeSliderTrackSettings{
					StartValueLabelEnabled: true,
					TickLabels:             []RangeSliderTrackTickLabelSettings{{Value: "50", Label: "half"}},
				},
			},
			expectedLayout: RangeSliderVerticalLayout{
				RootHeightRem:              2.375,
				TrackCenterRem:             0.5,
				TrackHeightRem:             0.375,
				BottomContentBelowTrackRem: 1.375,
			},
		},
		{
			name: "top bounds labels reserve top padding and move the track center down",
			settings: RangeSliderSettings{
				Size: RangeSliderSizeMd,
				Track: RangeSliderTrackSettings{
					StartValueLabelEnabled:  true,
					StartValueLabelPosition: RangeSliderTrackValueLabelPositionTop,
					EndValueLabelEnabled:    true,
					EndValueLabelPosition:   RangeSliderTrackValueLabelPositionTop,
				},
			},
			expectedLayout: RangeSliderVerticalLayout{
				RootHeightRem:              1.625,
				TrackCenterRem:             1.4375,
				TrackHeightRem:             0.375,
				BottomContentBelowTrackRem: 0,
			},
		},
		{
			name: "bottom bounds labels reserve bottom padding without tick labels",
			settings: RangeSliderSettings{
				Size: RangeSliderSizeMd,
				Track: RangeSliderTrackSettings{
					StartValueLabelEnabled:  true,
					StartValueLabelPosition: RangeSliderTrackValueLabelPositionBottom,
					EndValueLabelEnabled:    true,
					EndValueLabelPosition:   RangeSliderTrackValueLabelPositionBottom,
				},
			},
			expectedLayout: RangeSliderVerticalLayout{
				RootHeightRem:              1.625,
				TrackCenterRem:             0.1875,
				TrackHeightRem:             0.375,
				BottomContentBelowTrackRem: 1.25,
			},
		},
		{
			name: "tick labels alone reserve their full height below the track",
			settings: RangeSliderSettings{
				Size: RangeSliderSizeMd,
				Track: RangeSliderTrackSettings{
					TickLabels: []RangeSliderTrackTickLabelSettings{{Value: "50", Label: "half"}},
				},
			},
			expectedLayout: RangeSliderVerticalLayout{
				RootHeightRem:              1.75,
				TrackCenterRem:             0.1875,
				TrackHeightRem:             0.375,
				BottomContentBelowTrackRem: 1.375,
			},
		},
		{
			name: "tick labels with a closer offset reserve less bottom space",
			settings: RangeSliderSettings{
				Size: RangeSliderSizeMd,
				Track: RangeSliderTrackSettings{
					TickLabelOffsetRem: 0.125,
					TickLabels:         []RangeSliderTrackTickLabelSettings{{Value: "50", Label: "half"}},
				},
			},
			expectedLayout: RangeSliderVerticalLayout{
				RootHeightRem:              1.5,
				TrackCenterRem:             0.1875,
				TrackHeightRem:             0.375,
				BottomContentBelowTrackRem: 1.125,
			},
		},
		{
			name: "tick labels reserve bottom space and raise the track center",
			settings: RangeSliderSettings{
				Size: RangeSliderSizeMd,
				Track: RangeSliderTrackSettings{
					StartValueLabelEnabled:  true,
					StartValueLabelPosition: RangeSliderTrackValueLabelPositionBottom,
					EndValueLabelEnabled:    true,
					EndValueLabelPosition:   RangeSliderTrackValueLabelPositionBottom,
					TickLabels:              []RangeSliderTrackTickLabelSettings{{Value: "50", Label: "half"}},
				},
			},
			expectedLayout: RangeSliderVerticalLayout{
				RootHeightRem:              2.875,
				TrackCenterRem:             0.1875,
				TrackHeightRem:             0.375,
				BottomContentBelowTrackRem: 2.25,
			},
		},
		{
			name: "tick labels clear a bottom value bubble and keep the slider height",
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
			expectedLayout: RangeSliderVerticalLayout{
				RootHeightRem:              4.5,
				TrackCenterRem:             0.375,
				TrackHeightRem:             0.375,
				BottomContentBelowTrackRem: 3.5,
			},
		},
	}
	for _, testCase := range testCases {
		testingHandle.Run(testCase.name, func(testingHandle *testing.T) {
			actualLayout := testCase.settings.VerticalLayoutResolver()
			if actualLayout != testCase.expectedLayout {
				testingHandle.Errorf(
					"VerticalLayoutMismatch: got %+v, want %+v",
					actualLayout, testCase.expectedLayout,
				)
			}
		})
	}
}

func TestRangeSliderTickLabelOrientationResolver(testingHandle *testing.T) {
	testCases := []struct {
		name                string
		settings            RangeSliderSettings
		expectedOrientation string
		expectedAngle       float64
	}{
		{
			name:                "default orientation stays horizontal",
			settings:            RangeSliderSettings{},
			expectedOrientation: RangeSliderTrackTickLabelOrientationHorizontal,
			expectedAngle:       0,
		},
		{
			name: "diagonal uses the diagonal preset angle",
			settings: RangeSliderSettings{
				Track: RangeSliderTrackSettings{
					TickLabelOrientation: RangeSliderTrackTickLabelOrientationDiagonal,
				},
			},
			expectedOrientation: RangeSliderTrackTickLabelOrientationDiagonal,
			expectedAngle:       -45,
		},
		{
			name: "vertical uses the vertical preset angle",
			settings: RangeSliderSettings{
				Track: RangeSliderTrackSettings{
					TickLabelOrientation: RangeSliderTrackTickLabelOrientationVertical,
				},
			},
			expectedOrientation: RangeSliderTrackTickLabelOrientationVertical,
			expectedAngle:       -90,
		},
		{
			name: "custom uses the configured angle normalized around the half turn",
			settings: RangeSliderSettings{
				Track: RangeSliderTrackSettings{
					TickLabelOrientation: RangeSliderTrackTickLabelOrientationCustom,
					TickLabelAngle:       390,
				},
			},
			expectedOrientation: RangeSliderTrackTickLabelOrientationCustom,
			expectedAngle:       30,
		},
		{
			name: "custom normalizes a negative angle below the half turn",
			settings: RangeSliderSettings{
				Track: RangeSliderTrackSettings{
					TickLabelOrientation: RangeSliderTrackTickLabelOrientationCustom,
					TickLabelAngle:       -390,
				},
			},
			expectedOrientation: RangeSliderTrackTickLabelOrientationCustom,
			expectedAngle:       -30,
		},
		{
			name: "custom wraps a negative angle below minus half turn",
			settings: RangeSliderSettings{
				Track: RangeSliderTrackSettings{
					TickLabelOrientation: RangeSliderTrackTickLabelOrientationCustom,
					TickLabelAngle:       -181,
				},
			},
			expectedOrientation: RangeSliderTrackTickLabelOrientationCustom,
			expectedAngle:       179,
		},
		{
			name: "custom rejects a non-finite angle",
			settings: RangeSliderSettings{
				Track: RangeSliderTrackSettings{
					TickLabelOrientation: RangeSliderTrackTickLabelOrientationCustom,
					TickLabelAngle:       math.NaN(),
				},
			},
			expectedOrientation: RangeSliderTrackTickLabelOrientationCustom,
			expectedAngle:       0,
		},
		{
			name: "custom rejects an infinite angle",
			settings: RangeSliderSettings{
				Track: RangeSliderTrackSettings{
					TickLabelOrientation: RangeSliderTrackTickLabelOrientationCustom,
					TickLabelAngle:       math.Inf(1),
				},
			},
			expectedOrientation: RangeSliderTrackTickLabelOrientationCustom,
			expectedAngle:       0,
		},
		{
			name: "unknown orientation falls back to horizontal",
			settings: RangeSliderSettings{
				Track: RangeSliderTrackSettings{
					TickLabelOrientation: "unknown",
					TickLabelAngle:       -30,
				},
			},
			expectedOrientation: RangeSliderTrackTickLabelOrientationHorizontal,
			expectedAngle:       0,
		},
	}
	for _, testCase := range testCases {
		testingHandle.Run(testCase.name, func(testingHandle *testing.T) {
			actualOrientation := testCase.settings.tickLabelOrientationResolver()
			if actualOrientation != testCase.expectedOrientation {
				testingHandle.Errorf(
					"TickLabelOrientationMismatch: got %q, want %q",
					actualOrientation, testCase.expectedOrientation,
				)
			}
			actualAngle := testCase.settings.tickLabelAngleDegreesResolver()
			if actualAngle != testCase.expectedAngle {
				testingHandle.Errorf(
					"TickLabelAngleMismatch: got %v, want %v",
					actualAngle, testCase.expectedAngle,
				)
			}
		})
	}
}

func TestRangeSliderRendersTickLabelOrientationAttributes(testingHandle *testing.T) {
	var buffer bytes.Buffer
	renderErr := RangeSlider(RangeSliderSettings{
		Size: RangeSliderSizeMd,
		Track: RangeSliderTrackSettings{
			TickLabelOrientation: RangeSliderTrackTickLabelOrientationCustom,
			TickLabelAngle:       -30,
			TickLabels: []RangeSliderTrackTickLabelSettings{
				{Value: "50", Label: "half"},
			},
		},
	}).Render(context.Background(), &buffer)
	if renderErr != nil {
		testingHandle.Fatalf("RangeSliderRenderFailed: %v", renderErr)
	}
	renderedHtml := buffer.String()
	for _, expectedFragment := range []string{
		`data-ui-range-slider-root`,
		`data-ui-range-slider-root-padding-rem="1.375"`,
		`data-ui-range-slider-tick-label-angle="-30"`,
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
			name: "custom offset moves labels closer to the track",
			settings: RangeSliderSettings{
				Track: RangeSliderTrackSettings{
					TickLabelOffsetRem: 0.125,
					TickLabels:         []RangeSliderTrackTickLabelSettings{{Value: "50", Label: "half"}},
				},
			},
			expectedOffsetRem:   0.125,
			expectedOffsetClass: "top-full mt-[0.125rem]",
		},
		{
			name: "custom offset larger than bottom clearance wins",
			settings: RangeSliderSettings{
				Size: RangeSliderSizeMd,
				Track: RangeSliderTrackSettings{
					StartValueLabelEnabled:  true,
					StartValueLabelPosition: RangeSliderTrackValueLabelPositionBottom,
					TickLabelOffsetRem:      1.5,
					TickLabels:              []RangeSliderTrackTickLabelSettings{{Value: "50", Label: "half"}},
				},
			},
			expectedOffsetRem:   1.5,
			expectedOffsetClass: "top-full mt-[1.5rem]",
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
					TickLabelOffsetRem: 0.125,
					TickLabels:         []RangeSliderTrackTickLabelSettings{{Value: "50", Label: "half"}},
				},
			},
			expectedOffsetRem:   2.5,
			expectedOffsetClass: "top-full mt-[2.5rem]",
		},
		{
			name: "negative custom offset falls back to the default",
			settings: RangeSliderSettings{
				Track: RangeSliderTrackSettings{
					TickLabelOffsetRem: -1,
					TickLabels:         []RangeSliderTrackTickLabelSettings{{Value: "50", Label: "half"}},
				},
			},
			expectedOffsetRem:   0.375,
			expectedOffsetClass: "top-full mt-1.5",
		},
		{
			name: "non-finite custom offset falls back to the default",
			settings: RangeSliderSettings{
				Track: RangeSliderTrackSettings{
					TickLabelOffsetRem: math.NaN(),
					TickLabels:         []RangeSliderTrackTickLabelSettings{{Value: "50", Label: "half"}},
				},
			},
			expectedOffsetRem:   0.375,
			expectedOffsetClass: "top-full mt-1.5",
		},
		{
			name: "infinite custom offset falls back to the default",
			settings: RangeSliderSettings{
				Track: RangeSliderTrackSettings{
					TickLabelOffsetRem: math.Inf(1),
					TickLabels:         []RangeSliderTrackTickLabelSettings{{Value: "50", Label: "half"}},
				},
			},
			expectedOffsetRem:   0.375,
			expectedOffsetClass: "top-full mt-1.5",
		},
	}
	for _, testCase := range testCases {
		testingHandle.Run(testCase.name, func(testingHandle *testing.T) {
			actualOffset := testCase.settings.bottomTickLabelOffsetRemResolver()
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
