package uiDisplay

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestAlertRendersSpacingModes(testingHandle *testing.T) {
	renderAlertHtml := func(settings AlertSettings) string {
		testingHandle.Helper()
		var buffer bytes.Buffer
		renderErr := Alert(settings).Render(context.Background(), &buffer)
		if renderErr != nil {
			testingHandle.Fatalf("AlertRenderFailed: %v", renderErr)
		}
		return buffer.String()
	}

	defaultHtml := renderAlertHtml(AlertSettings{
		Title:       "Default",
		Description: "Default spacing",
		Variation:   AlertVariationInfo,
	})
	for _, expectedFragment := range []string{"gap-3 p-4", "mt-0.5"} {
		if !strings.Contains(defaultHtml, expectedFragment) {
			testingHandle.Errorf("DefaultAlertMissingFragment(%q)", expectedFragment)
		}
	}

	denseHtml := renderAlertHtml(AlertSettings{
		Title:       "Dense",
		Description: "Dense spacing",
		Variation:   AlertVariationInfo,
		Size:        AlertSizeXs,
		IsDense:     true,
	})
	for _, expectedFragment := range []string{"gap-2 p-2", "text-xs", "mt-0"} {
		if !strings.Contains(denseHtml, expectedFragment) {
			testingHandle.Errorf("DenseAlertMissingFragment(%q)", expectedFragment)
		}
	}
	for _, forbiddenFragment := range []string{"gap-3", "p-4", "mt-0.5"} {
		if strings.Contains(denseHtml, forbiddenFragment) {
			testingHandle.Errorf("DenseAlertKeptFragment(%q)", forbiddenFragment)
		}
	}

	denseLargeHtml := renderAlertHtml(AlertSettings{
		Title:       "Large dense",
		Description: "Large dense spacing",
		Variation:   AlertVariationSuccess,
		Size:        AlertSizeLg,
		IsDense:     true,
	})
	for _, expectedFragment := range []string{
		"gap-2 p-2", "text-lg", "ph-duotone text-2xl", "mt-0",
	} {
		if !strings.Contains(denseLargeHtml, expectedFragment) {
			testingHandle.Errorf("DenseLargeAlertMissingFragment(%q)", expectedFragment)
		}
	}
}
