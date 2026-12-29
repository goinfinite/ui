package main

import (
	"fmt"

	"github.com/a-h/templ"
	uiForm "github.com/goinfinite/ui/src/form"
	uiStructural "github.com/goinfinite/ui/src/structural"
)

const dataTableDemoItemsPerPage uiStructural.ItemsPerPage = 5

var dataTableDemoStaticItemsPerPageOptions = []uiStructural.ItemsPerPage{5, 10, 25, 50}

var dataTableDemoRecords = buildDemoServerRecords()

func demoTablePageCountResolver(
	itemsTotal uint, itemsPerPage uiStructural.ItemsPerPage,
) uint {
	itemsPerPageCount := uint(itemsPerPage)
	return (itemsTotal + itemsPerPageCount - 1) / itemsPerPageCount
}

var dataTableDemoPagesTotal = demoTablePageCountResolver(
	uint(len(dataTableDemoRecords)), dataTableDemoItemsPerPage,
)

type DemoServerRecord struct {
	Id          string
	Name        string
	Status      string
	CpuCores    string
	CreatedAt   string
	Description string
}

func buildDemoServerRecords() []DemoServerRecord {
	names := []string{
		"alpha", "bravo", "charlie", "delta", "echo",
		"foxtrot", "golf", "hotel", "india", "juliett",
		"kilo", "lima", "mike", "november", "oscar",
		"papa", "quebec", "romeo", "sierra", "tango",
		"uniform", "victor", "whiskey", "xray", "yankee",
	}
	descriptions := []string{
		"Handles the public API traffic for the primary region and drains connections during rolling deploys.",
		"Runs the nightly batch jobs, the reporting pipeline, and the weekly archive export.",
		"Hosts the internal dashboard, the metrics collector, and the alerting rules engine.",
		"Serves the static assets, the image resizing service, and the signed download links.",
		"Runs the message queue workers, the retry scheduler, and the dead letter processor.",
	}
	statuses := []string{"running", "running", "stopped"}
	cpuCores := []string{"2", "4", "1", "8", "2", "16"}
	records := make([]DemoServerRecord, 0, len(names))
	for index, name := range names {
		records = append(records, DemoServerRecord{
			Id:          fmt.Sprintf("srv-%02d", index+1),
			Name:        name,
			Description: descriptions[index%len(descriptions)],
			Status:      statuses[index%len(statuses)],
			CpuCores:    cpuCores[index%len(cpuCores)],
			CreatedAt:   fmt.Sprintf("2026-09-%02d", index+1),
		})
	}
	return records
}

func buildDemoEnvironmentOptions() []uiForm.SelectLabelValueOption {
	return []uiForm.SelectLabelValueOption{
		{Label: "production", Value: "production"},
		{Label: "staging", Value: "staging"},
	}
}

func buildDemoRegionOptions() []uiForm.SelectLabelValueOption {
	return []uiForm.SelectLabelValueOption{
		{Label: "us-east-1", Value: "us-east-1"},
		{Label: "eu-west-1", Value: "eu-west-1"},
	}
}

func buildDemoRecordStatusOptions() []uiForm.SelectLabelValueOption {
	return []uiForm.SelectLabelValueOption{
		{Label: "running", Value: "running"},
		{Label: "stopped", Value: "stopped"},
	}
}

func buildDemoRecordFilters() []uiStructural.FilterSettings {
	return []uiStructural.FilterSettings{
		{
			Key:          "name",
			Label:        "Name",
			Kind:         uiStructural.FilterKindTextContains,
			MatchPattern: uiStructural.FilterMatchPatternContains,
		},
		{
			Key:     "status",
			Label:   "Status",
			Kind:    uiStructural.FilterKindEnumSelect,
			Options: buildDemoRecordStatusOptions(),
		},
		{Key: "cpu", Label: "CPU", Kind: uiStructural.FilterKindNumberRange},
	}
}

func buildDemoServerTableColumns() []uiStructural.DataTableColumnSettings[DemoServerRecord] {
	return []uiStructural.DataTableColumnSettings[DemoServerRecord]{
		{
			Label:        "Name",
			SortKey:      "name",
			WidthPercent: 30,
			CellRenderer: func(record DemoServerRecord) templ.Component {
				return DemoServerTextCell(record.Name)
			},
		},
		{
			Label:        "Status",
			WidthPercent: 20,
			CellRenderer: func(record DemoServerRecord) templ.Component {
				return DemoServerStatusCell(record.Status)
			},
		},
		{
			Label:        "CPU cores",
			SortKey:      "cpuCores",
			Alignment:    uiStructural.TextAlignmentRight,
			WidthPercent: 15,
			CellRenderer: func(record DemoServerRecord) templ.Component {
				return DemoServerTextCell(record.CpuCores)
			},
		},
		{
			Label:        "Created at",
			SortKey:      "createdAt",
			WidthPercent: 20,
			CellRenderer: func(record DemoServerRecord) templ.Component {
				return DemoServerTextCell(record.CreatedAt)
			},
		},
	}
}

func buildDemoPlainTableColumns() []uiStructural.DataTableColumnSettings[DemoServerRecord] {
	return []uiStructural.DataTableColumnSettings[DemoServerRecord]{
		{
			Label: "Name",
			CellRenderer: func(record DemoServerRecord) templ.Component {
				return DemoServerTextCell(record.Name)
			},
		},
		{
			Label: "Status",
			CellRenderer: func(record DemoServerRecord) templ.Component {
				return DemoServerStatusCell(record.Status)
			},
		},
		{
			Label:     "CPU cores",
			Alignment: uiStructural.TextAlignmentRight,
			CellRenderer: func(record DemoServerRecord) templ.Component {
				return DemoServerTextCell(record.CpuCores)
			},
		},
	}
}

func buildDemoTooltipActionColumns() []uiStructural.DataTableColumnSettings[DemoServerRecord] {
	columns := buildDemoPlainTableColumns()
	return append(columns, uiStructural.DataTableColumnSettings[DemoServerRecord]{
		Label:     "Actions",
		Alignment: uiStructural.TextAlignmentRight,
		CellRenderer: func(record DemoServerRecord) templ.Component {
			return DemoTooltipActionCell(record)
		},
	})
}

func buildDemoColumnShowcaseColumns() []uiStructural.DataTableColumnSettings[DemoServerRecord] {
	return []uiStructural.DataTableColumnSettings[DemoServerRecord]{
		{
			Label:        "Name",
			SortKey:      "name",
			WidthPercent: 20,
			CellRenderer: func(record DemoServerRecord) templ.Component {
				return DemoServerTextCell(record.Name)
			},
		},
		{
			Label:         "Description",
			MaxWidthClass: "max-w-72 truncate",
			CellRenderer: func(record DemoServerRecord) templ.Component {
				return DemoServerTextCell(record.Description)
			},
		},
		{
			Label:        "Status",
			Alignment:    uiStructural.TextAlignmentCenter,
			WidthPercent: 15,
			CellRenderer: func(record DemoServerRecord) templ.Component {
				return DemoServerStatusCell(record.Status)
			},
		},
		{
			Label:        "CPU cores",
			SortKey:      "cpuCores",
			Alignment:    uiStructural.TextAlignmentRight,
			WidthPercent: 12,
			CellRenderer: func(record DemoServerRecord) templ.Component {
				return DemoServerTextCell(record.CpuCores)
			},
		},
		{
			Label:         "Created at",
			MinWidthClass: "min-w-28",
			CellRenderer: func(record DemoServerRecord) templ.Component {
				return DemoServerTextCell(record.CreatedAt)
			},
		},
	}
}

func buildDemoStylingColumns() []uiStructural.DataTableColumnSettings[DemoServerRecord] {
	return []uiStructural.DataTableColumnSettings[DemoServerRecord]{
		{
			Label:     "Name",
			CellClass: "font-bold",
			CellRenderer: func(record DemoServerRecord) templ.Component {
				return DemoServerPlainTextCell(record.Name)
			},
		},
		{
			Label: "Status",
			CellRenderer: func(record DemoServerRecord) templ.Component {
				return DemoServerStatusCell(record.Status)
			},
		},
		{
			Label:     "CPU cores",
			Alignment: uiStructural.TextAlignmentRight,
			CellRenderer: func(record DemoServerRecord) templ.Component {
				return DemoServerPlainTextCell(record.CpuCores)
			},
		},
	}
}

func buildDemoDataTableSettings(
	records []DemoServerRecord, pageNumber uint,
	itemsPerPage uiStructural.ItemsPerPage,
) uiStructural.DataTableSettings[DemoServerRecord] {
	itemsPerPageCount := uint(itemsPerPage)
	firstIndex := pageNumber * itemsPerPageCount
	lastIndex := min(firstIndex+itemsPerPageCount, uint(len(records)))
	pagesTotal := demoTablePageCountResolver(uint(len(records)), itemsPerPage)
	return uiStructural.DataTableSettings[DemoServerRecord]{
		Columns: buildDemoServerTableColumns(),
		Rows:    records[firstIndex:lastIndex],
		QueryUrlTemplate: "assets/dataTableDemoRefreshFragments.json" +
			"?page=" + uiStructural.DataTableUrlPlaceholderPageNumber +
			"&itemsPerPage=" + uiStructural.DataTableUrlPlaceholderItemsPerPage +
			"&sort=" + uiStructural.DataTableUrlPlaceholderSortKey +
			"&direction=" + uiStructural.DataTableUrlPlaceholderSortDirection +
			"&search=" + uiStructural.DataTableUrlPlaceholderSearch,
		InitialFilterValues:     map[string]any{"status": "running"},
		Filters:                 buildDemoRecordFilters(),
		Id:                      "data-table-demo-table",
		ItemsPerPage:            itemsPerPage,
		ItemsPerPageSizeChoices: []uiStructural.ItemsPerPage{dataTableDemoItemsPerPage, uiStructural.ItemsPerPage(len(records))},
		ItemsTotal:              uint(len(records)),
		PageNumber:              pageNumber,
		PagesTotal:              pagesTotal,
		RowIdResolver:           func(record DemoServerRecord) string { return record.Id },
		RowLabelResolver:        func(record DemoServerRecord) string { return record.Name },
		InitialSortKey:          "name",
		InitialSortDirection:    uiStructural.DataTableSortDirectionAsc,
	}
}

func dataTableDemoStaticItemsPerPageResolver(itemsTotal uint) uiStructural.ItemsPerPage {
	for _, itemsPerPageOption := range dataTableDemoStaticItemsPerPageOptions {
		if uint(itemsPerPageOption) >= itemsTotal {
			return itemsPerPageOption
		}
	}
	return uiStructural.ItemsPerPage(itemsTotal)
}

func buildDemoStaticTableSettings(
	id string, paginationAriaLabel string,
	columns []uiStructural.DataTableColumnSettings[DemoServerRecord],
	rows []DemoServerRecord,
) uiStructural.DataTableSettings[DemoServerRecord] {
	itemsTotal := uint(len(rows))
	itemsPerPage := dataTableDemoStaticItemsPerPageResolver(itemsTotal)
	pagesTotal := demoTablePageCountResolver(itemsTotal, itemsPerPage)
	return uiStructural.DataTableSettings[DemoServerRecord]{
		Columns:                 columns,
		Rows:                    rows,
		Id:                      id,
		ItemsPerPage:            itemsPerPage,
		ItemsPerPageSizeChoices: []uiStructural.ItemsPerPage{itemsPerPage},
		ItemsTotal:              itemsTotal,
		PageNumber:              0,
		PaginationAriaLabel:     paginationAriaLabel,
		PagesTotal:              pagesTotal,
	}
}

func buildDemoLoadMoreTableSettings(cursor uint) uiStructural.DataTableSettings[DemoServerRecord] {
	itemsPerPageCount := uint(dataTableDemoItemsPerPage)
	firstIndex := cursor * itemsPerPageCount
	lastIndex := min(firstIndex+itemsPerPageCount, uint(len(dataTableDemoRecords)))
	hasMore := lastIndex < uint(len(dataTableDemoRecords))
	nextCursor := ""
	if hasMore {
		nextCursor = fmt.Sprintf("%d", cursor+1)
	}
	return uiStructural.DataTableSettings[DemoServerRecord]{
		Columns: buildDemoPlainTableColumns(),
		Rows:    dataTableDemoRecords[firstIndex:lastIndex],
		QueryUrlTemplate: "assets/dataTableDemoLoadMoreFragments.json" +
			"?cursor=" + uiStructural.DataTableUrlPlaceholderCursor +
			"&search=" + uiStructural.DataTableUrlPlaceholderSearch,
		Filters:        buildDemoRecordFilters(),
		Id:             "data-table-demo-load-more",
		IsLoadMoreMode: true,
		HasMore:        hasMore,
		NextCursor:     nextCursor,
	}
}
