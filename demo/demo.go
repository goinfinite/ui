package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"

	uiStructural "github.com/goinfinite/ui/src/structural"
)

//go:embed dataTableDemoRouting.js
var dataTableDemoRoutingScript string

//go:embed remoteSearchableSelectDemoRouting.js
var remoteSearchableSelectDemoRoutingScript string

//go:embed buttonDemoState.js
var buttonDemoAlpineState string

//go:embed chartDemoState.js
var chartDemoAlpineState string

//go:embed multiColumnRepeatableFieldsetDemoState.js
var multiColumnRepeatableFieldsetDemoAlpineState string

//go:embed fileUploadDemoRouting.js
var fileUploadDemoRoutingScript string

//go:embed advancedExampleLoader.js
var advancedExampleLoaderScript string

const (
	dataTableDemoFragmentsAssetPath         = "docs/assets/dataTableDemoRefreshFragments.json"
	dataTableDemoLoadMoreFragmentsAssetPath = "docs/assets/dataTableDemoLoadMoreFragments.json"
	carouselDemoFragmentsAssetPath          = "docs/assets/carouselDemoRefreshFragments.json"
	carouselTooltipDemoFragmentsAssetPath   = "docs/assets/carouselTooltipDemoRefreshFragments.json"
	carouselDemoItemsPerPage                = 6
)

type demoGenerator struct{}

func (generator demoGenerator) reconcileOutput(
	outputPath string, outputBody []byte,
) error {
	existingBody, readErr := os.ReadFile(outputPath)
	if readErr == nil && bytes.Equal(existingBody, outputBody) {
		return nil
	}
	if readErr != nil && !errors.Is(readErr, os.ErrNotExist) {
		return errors.New(
			"ReadDemoOutputFailed (" + outputPath + "): " + readErr.Error(),
		)
	}
	writeErr := os.WriteFile(outputPath, outputBody, 0o644)
	if writeErr != nil {
		return errors.New(
			"WriteDemoOutputFailed (" + outputPath + "): " + writeErr.Error(),
		)
	}
	return nil
}

func (generator demoGenerator) renderIndex(
	registry *advancedExampleRegistry,
) error {
	indexBody := &bytes.Buffer{}
	renderContext := registry.contextAttacher(context.Background())
	renderErr := DemoIndex().Render(renderContext, indexBody)
	if renderErr != nil {
		return errors.New(
			"RenderHtmlFailed (index.html): " + renderErr.Error(),
		)
	}
	return generator.reconcileOutput("docs/index.html", indexBody.Bytes())
}

func (generator demoGenerator) formatFragmentKey(
	pageNumber uint, itemsPerPage uiStructural.ItemsPerPage,
) string {
	return fmt.Sprintf("%d-%d", pageNumber, itemsPerPage)
}

func (generator demoGenerator) renderDataTableFragment(
	pageNumber uint, itemsPerPage uiStructural.ItemsPerPage,
) (string, error) {
	fragmentBody := &bytes.Buffer{}
	renderErr := DataTableRefreshFragment(pageNumber, itemsPerPage).
		Render(context.Background(), fragmentBody)
	if renderErr != nil {
		return "", errors.New(
			"RenderDataTableFragmentFailed: " + renderErr.Error(),
		)
	}
	return fragmentBody.String(), nil
}

func (generator demoGenerator) renderCarouselFragment(
	pageNumber uint, itemsPerPage uiStructural.ItemsPerPage,
) (string, error) {
	fragmentBody := &bytes.Buffer{}
	renderErr := CarouselRefreshFragment(pageNumber, itemsPerPage).
		Render(context.Background(), fragmentBody)
	if renderErr != nil {
		return "", errors.New(
			"RenderCarouselFragmentFailed: " + renderErr.Error(),
		)
	}
	return fragmentBody.String(), nil
}

func (generator demoGenerator) buildFragmentMap(
	fragmentCount uint,
	fragmentKeyFormatter func(uint) string,
	renderFragment func(uint) (string, error),
) (map[string]string, error) {
	fragments := map[string]string{}
	for fragmentIndex := range fragmentCount {
		fragmentBody, err := renderFragment(fragmentIndex)
		if err != nil {
			return nil, err
		}
		fragments[fragmentKeyFormatter(fragmentIndex)] = fragmentBody
	}
	return fragments, nil
}

func (generator demoGenerator) buildFragments(
	pagesTotal uint, itemsPerPage, allRecordsItemsPerPage uiStructural.ItemsPerPage,
	renderFragment func(
		pageNumber uint, itemsPerPage uiStructural.ItemsPerPage,
	) (string, error),
) (map[string]string, error) {
	fragments, err := generator.buildFragmentMap(
		pagesTotal,
		func(pageNumber uint) string {
			return generator.formatFragmentKey(pageNumber, itemsPerPage)
		},
		func(pageNumber uint) (string, error) {
			return renderFragment(pageNumber, itemsPerPage)
		},
	)
	if err != nil {
		return nil, err
	}
	allRecordsBody, err := renderFragment(0, allRecordsItemsPerPage)
	if err != nil {
		return nil, err
	}
	fragments[generator.formatFragmentKey(0, allRecordsItemsPerPage)] = allRecordsBody
	return fragments, nil
}

func (generator demoGenerator) buildDataTableFragments() (map[string]string, error) {
	return generator.buildFragments(
		dataTableDemoPagesTotal, dataTableDemoItemsPerPage,
		uiStructural.ItemsPerPage(len(dataTableDemoRecords)),
		generator.renderDataTableFragment,
	)
}

func (generator demoGenerator) renderDataTableLoadMoreFragment(
	cursorValue uint,
) (string, error) {
	fragmentBody := &bytes.Buffer{}
	renderErr := DataTableLoadMoreRefreshFragment(cursorValue).
		Render(context.Background(), fragmentBody)
	if renderErr != nil {
		return "", errors.New(
			"RenderDataTableLoadMoreFragmentFailed: " + renderErr.Error(),
		)
	}
	return fragmentBody.String(), nil
}

func (generator demoGenerator) buildDataTableLoadMoreFragments() (map[string]string, error) {
	return generator.buildFragmentMap(
		dataTableDemoPagesTotal,
		func(cursorValue uint) string { return fmt.Sprintf("%d", cursorValue) },
		generator.renderDataTableLoadMoreFragment,
	)
}

func (generator demoGenerator) buildCarouselFragments() (map[string]string, error) {
	carouselItemsPerPage := uiStructural.ItemsPerPage(carouselDemoItemsPerPage)
	carouselDemoPagesTotal := demoTablePageCountResolver(
		uint(len(dataTableDemoRecords)), carouselItemsPerPage,
	)
	return generator.buildFragments(
		carouselDemoPagesTotal, carouselItemsPerPage,
		uiStructural.ItemsPerPage(len(dataTableDemoRecords)),
		generator.renderCarouselFragment,
	)
}

func (generator demoGenerator) renderCarouselTooltipFragment(
	pageNumber uint, itemsPerPage uiStructural.ItemsPerPage,
) (string, error) {
	fragmentBody := &bytes.Buffer{}
	renderErr := CarouselTooltipRefreshFragment(pageNumber, itemsPerPage).
		Render(context.Background(), fragmentBody)
	if renderErr != nil {
		return "", errors.New(
			"RenderCarouselTooltipFragmentFailed: " + renderErr.Error(),
		)
	}
	return fragmentBody.String(), nil
}

func (generator demoGenerator) buildCarouselTooltipFragments() (map[string]string, error) {
	carouselItemsPerPage := uiStructural.ItemsPerPage(carouselDemoItemsPerPage)
	carouselDemoPagesTotal := demoTablePageCountResolver(
		uint(len(dataTableDemoRecords)), carouselItemsPerPage,
	)
	return generator.buildFragments(
		carouselDemoPagesTotal, carouselItemsPerPage,
		uiStructural.ItemsPerPage(len(dataTableDemoRecords)),
		generator.renderCarouselTooltipFragment,
	)
}

func (generator demoGenerator) writeFragmentsAsset(
	assetPath string, fragments map[string]string,
) error {
	fragmentsBody := &bytes.Buffer{}
	fragmentsEncoder := json.NewEncoder(fragmentsBody)
	fragmentsEncoder.SetEscapeHTML(false)
	encodeErr := fragmentsEncoder.Encode(fragments)
	if encodeErr != nil {
		return errors.New(
			"EncodeDemoFragmentsFailed (" + assetPath + "): " +
				encodeErr.Error(),
		)
	}
	return generator.reconcileOutput(assetPath, fragmentsBody.Bytes())
}

func (generator demoGenerator) removeStaleAdvancedExampleAssets(
	assetDirectory string, currentAssetPaths map[string]bool,
) error {
	directoryEntries, readErr := os.ReadDir(assetDirectory)
	if readErr != nil {
		return errors.New(
			"ReadAdvancedExamplesDirectoryFailed: " + readErr.Error(),
		)
	}
	for _, directoryEntry := range directoryEntries {
		entryPath := assetDirectory + "/" + directoryEntry.Name()
		if currentAssetPaths[entryPath] {
			continue
		}
		removeErr := os.Remove(entryPath)
		if removeErr != nil {
			return errors.New(
				"RemoveStaleAdvancedExampleAssetFailed (" + entryPath + "): " +
					removeErr.Error(),
			)
		}
	}
	return nil
}

func (generator demoGenerator) writeAdvancedExampleAssets(
	registry *advancedExampleRegistry,
) error {
	panelsBySection, err := registry.renderPanelsBySection()
	if err != nil {
		return err
	}
	assetDirectory := "docs/" + advancedExamplesAssetDirectory
	mkdirErr := os.MkdirAll(assetDirectory, 0o755)
	if mkdirErr != nil {
		return errors.New(
			"CreateAdvancedExamplesDirectoryFailed: " + mkdirErr.Error(),
		)
	}
	currentAssetPaths := map[string]bool{}
	for sectionId, panelsByKey := range panelsBySection {
		assetPath := "docs/" + advancedExampleAssetPathBuilder(sectionId)
		currentAssetPaths[assetPath] = true
		writeErr := generator.writeFragmentsAsset(assetPath, panelsByKey)
		if writeErr != nil {
			return writeErr
		}
	}
	return generator.removeStaleAdvancedExampleAssets(
		assetDirectory, currentAssetPaths,
	)
}

func main() {
	generator := demoGenerator{}
	registry := &advancedExampleRegistry{}
	renderErr := generator.renderIndex(registry)
	if renderErr != nil {
		slog.Error("RenderDemoIndexFailed", slog.String("err", renderErr.Error()))
		os.Exit(1)
	}
	advancedWriteErr := generator.writeAdvancedExampleAssets(registry)
	if advancedWriteErr != nil {
		slog.Error(
			"WriteAdvancedExampleAssetsFailed",
			slog.String("err", advancedWriteErr.Error()),
		)
		os.Exit(1)
	}
	fragmentAssets := []struct {
		assetPath      string
		buildFragments func() (map[string]string, error)
		failureLogKey  string
	}{
		{
			assetPath:      dataTableDemoFragmentsAssetPath,
			buildFragments: generator.buildDataTableFragments,
			failureLogKey:  "WriteDataTableDemoFragmentsFailed",
		},
		{
			assetPath:      dataTableDemoLoadMoreFragmentsAssetPath,
			buildFragments: generator.buildDataTableLoadMoreFragments,
			failureLogKey:  "WriteDataTableDemoLoadMoreFragmentsFailed",
		},
		{
			assetPath:      carouselDemoFragmentsAssetPath,
			buildFragments: generator.buildCarouselFragments,
			failureLogKey:  "WriteCarouselDemoFragmentsFailed",
		},
		{
			assetPath:      carouselTooltipDemoFragmentsAssetPath,
			buildFragments: generator.buildCarouselTooltipFragments,
			failureLogKey:  "WriteCarouselTooltipDemoFragmentsFailed",
		},
	}
	for _, fragmentAsset := range fragmentAssets {
		fragments, buildErr := fragmentAsset.buildFragments()
		if buildErr != nil {
			slog.Error(
				fragmentAsset.failureLogKey, slog.String("err", buildErr.Error()),
			)
			os.Exit(1)
		}
		writeErr := generator.writeFragmentsAsset(fragmentAsset.assetPath, fragments)
		if writeErr != nil {
			slog.Error(
				fragmentAsset.failureLogKey, slog.String("err", writeErr.Error()),
			)
			os.Exit(1)
		}
	}
}
