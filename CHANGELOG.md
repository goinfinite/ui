# Changelog

```log
0.4.3 - 2026/12/30
fix: register Alpine state scripts inside x-if templates and out-of-band swaps, scoped to swapped nodes and cleaned up after execution
feat: add IsClearable to NumberRangeInputField to write an empty string on an empty commit, keep the slider at minimum, and submit an empty field
feat: add SetDefaultBorderRadius to control the shared border radius of component surfaces from square edges through Xl and the existing larger radius tokens
feat: add RangeSlider Track.TickLabelOrientation with horizontal, diagonal, vertical, and custom angle modes with measured spacing and a TickLabelOffsetRem gap override
fix: keep RangeSlider Track.TickLabels inside the track and reserve top/bottom padding for Track value labels so adjacent sliders do not overlap
fix: include the final RangeSlider track endpoint in tick marks
fix: align the NumberRangeInputField slider track with the number fieldset and reserve the tick-label space below it
test: cover HTMX swap state registration and trusted template script scoping, clamped and rotated tick labels, custom tick-label offsets, endpoint tick marks, and the aligned NumberRangeInputField track
docs: update the component contexts, add tick label orientation demos, and regenerate the demo page

0.4.2 - 2026/12/29
fix: show every SearchableSelectInput option when reopening a selected single select
fix: reset SearchableSelectInput search state on bound changes and custom values
fix: sync InputField Alpine state and floating legend when Chrome autofills
test: cover reopened searchable select options and InputField autofill state sync
docs: update the form context and regenerate the demo page

0.4.1 - 2026/12/29
fix: keep form text inputs and textareas dark and readable when Chrome autofills them
test: cover Chrome autofill styling across the form text inputs and textareas
test: seed the DateTimePicker Locale and Bounds demo state
docs: update the form context and regenerate the demo page

0.4.0 - 2026/12/28
feat: add unpaginated Load more mode to DataTable with cursor placeholder, row appending, local retry, and reset on filter/search changes
feat: add FilterSettings.MatchPattern and emit matchPatterns from active filters in refresh URLs
feat: add ChartProgressTooltipSettings and render the shared hover/focus tooltip on progress charts without Vega
feat: add IsDense to Alert for compact padding, gap, and icon alignment
feat: add separate input/slider bounds, state paths, live input sync, and tick text labels to NumberRangeInputField and RangeSlider
feat: add ActionButtonTooltipBackgroundColor to PasswordInput and pass it to both action button tooltips
fix: keep the InputField floating legend and spacing visible for numeric zero and treat only empty values as empty
fix: position select dropdowns in the fixed viewport layer
feat: add HTML content and size classes to ChartProgressTooltipSettings and its own demo
feat: expose PasswordInput action button colors, ring, text, and icon settings
fix: place custom modal header actions beside the header content
fix: keep slider-driven number range values inside input bounds and steps
fix: recalculate select dropdown position when filtered or remote options change
fix: invalidate deferred dropdown opening on close and destroy
fix: process HTMX in appended load-more rows and block load more after refresh failure
fix: clear range slider tick labels from bottom bubbles and bounds icons
fix: keep progress tooltip wrapper width
test: cover load more, match patterns, progress tooltips, dense alerts, and number range bounds and tick labels
test: cover password tooltips, numeric-zero input values, and modal dropdown positioning
fix: name modal dialogs and their action buttons, and align demo records and chart labels
chore: upgrade Go to 1.27.5, templ to 0.3.1118, and module and test dependencies
fix: give action-state buttons a real wrapper box and let repeatable fieldsets scroll horizontally
docs: add a FilterBar match-pattern demo with a live refresh URL preview
docs: update the readmes, contexts, feature map, and demo page

0.3.3 - 2026/10/28
fix: remove the plaintext password readouts from the demo, make the modal save-request test deterministic, move the countdown restart control beside the triggered countdown, and show a zero dynamic SelectInput value in the trigger
fix: let the MultiColumnRepeatableFieldset bulk edit round-trip delimiters, newlines, and literal backslashes, reject conflicting delimiters, keep properties outside the columns on the bound rows, and leave unchanged cells with their original value and type
fix: keep the PasswordInput Caps Lock hint to key events from its input, show unmatched dynamic multi-select values as their selected value, keep a dynamic single-select option's value type, and floor negative fractional Unix timestamps before the date conversion
fix: let SelectInput single-select change events bubble to parent listeners, so delegated validation and autosave see dynamic and static picks alike
fix: derive the SelectInput dynamic option and index aliases from the bound state path and OnChangeFunc, so a state path or callback named option, dynamicOption, or optionIndex cannot be shadowed
fix: store the original option value in the SelectInput dynamic multi-select state, so a numeric option stays numeric
fix: match SelectInput dynamic options by strict value identity, so numeric zero and string zero are distinct options
fix: keep MultiColumnRepeatableFieldset bulk-edit rows in their current order when an edit duplicates a line
fix: keep the SelectInput legend visible when a dynamic single-select holds numeric zero
test: share the Button render cases and cover the zero dynamic option, the numeric dynamic option, the zero legend, the numeric multi-select round trip, the typed option identity, the dynamic loop alias collisions, the callback alias collision, the bulk-edit duplicate order, the bubbled single-select change event, the bulk-edit escapes, reconciliation, and unchanged cells, the Caps Lock target filtering, the unmatched multi-select fallback, and the negative fractional timestamp
docs: update the form readme, context, and feature map, and regenerate the demo page
docs: require Go 1.27.3 in the installation steps
feat: add MultiColumnRepeatableFieldset.BulkEdit, a toggle between the row table and a delimiter-separated textarea that parses each edit back into the bound rows, preserves the rows on a no-edit toggle, supports checkbox and select cells, defaults the delimiter to = for two columns and | for more, and adds AddRowButton and BulkEditButton styles with lowercase default labels
feat: add UiToolset.UnixTimestamp.ToIsoDate and ToRfc1123 for Unix seconds, rejecting timestamps outside UTC years 0000-9999
feat: add FormId to ButtonSettings and make tracked submits follow the named form, including one mounted after init, so the pending state and double-submit guard still apply
feat: add IconTop, CountdownSeconds, and one-way state paths for the Button label and action labels; merge the action and countdown data into one buttonState scope
feat: add a Caps Lock hint to PasswordInput with custom text, one-way text path, color, case, and a hide setting
feat: add LabelOneWayStatePath to the label-bearing form components, including the DateTimePicker range Start and End accessible names, OptionsOneWayStatePath to SelectInput, DescriptionOneWayStatePath to FileUploadInput, and AriaLabelOneWayStatePath to CheckboxInput and RangeSlider
fix: raise the demo metadata label colors to text-neutral-400 and re-record the axe baseline
fix: keep the modal footer form open after a failed save so the user can retry
fix: keep the first floating label inside the modal footer form scroll area
test: cover the FormId tracked submit, dynamic labels and options, the timestamp bound, and the Caps Lock hint, and record golden budgets for the Button action state and NumberRangeInputField slider drag
test: cover the bulk-edit render, the textarea round trip, the no-edit toggle, the typed cells, the multi-column delimiter default, the custom delimiter, and the button styles
docs: extend the icon, label, and option examples, add countdown and modal footer form examples, and regenerate the demo page
docs: add the environment variable, typed, port-binding, and custom-delimiter bulk-edit examples and the button style example, and regenerate the demo page

0.3.2 - 2026/10/17
feat: center the DateTimePicker time row on SelectInput and add an optional IANA timezone select that sits beside the time when the field is wide enough, wraps below when it is not, and writes the UTC offset into the datetime value
feat: add DateTimePickerTimeSelectorStyle and TimeSelectorSize, so the time selects take the SelectInput trigger and dropdown surfaces
feat: add TextCase, DoneButtonLabel, DoneButtonIconLeft, DoneButtonIconRight, DoneButtonSize, and DateTimePickerDoneButtonStyle to the DateTimePicker, whose Done action now defaults to the ph-check icon at the label size and lowercase text
feat: add CalendarBackgroundColor, CalendarBorderColor, CalendarBorderRadius, and CalendarButtonIconColor to DateTimePickerStyle, and show the calendar surface and every day color in the appearance demo
feat: split the DateTimePicker range field into captioned Start and End sides with a divider, and paint the calendar span as one continuous band with rounded ends
feat: share the PasswordInput action-button recipe with the DateTimePicker calendar toggle through CalendarButtonStyle
docs: update the DateTimePicker readme, context, and feature map, and merge the overlapping demo examples into date, time, and timezone plus appearance and text case
feat: add IconSizeClass and TextSizeClass to the Button, so a caller sizes the icon and the label on their own
fix: match the DateTimePicker field height to the InputField by moving the input padding onto the input and by sizing the calendar toggle and the Done icon to the field
fix: put the DateTimePicker calendar toggle and hint icon on the input text line and center the calendar glyph's ink on the value, so single, empty, and range fields all keep the icons level with the value
fix: keep the DateTimePicker timezone select to datetime mode and seed the zone from its two-way state path
fix: keep the DateTimePicker range order and bounds checks consistent across day picks, time commits, and date-only bounds
docs: shorten the DateTimePicker demo descriptions and give the appearance example a distinct calendar surface, day, and selection palette
test: cover the DateTimePicker time selector, timezone, range captions, band, TextCase, and Done customization
feat: show the percent inside each pie slice that is wide enough, and draw every in-fill slice label on a settable pill through Slices.SliceLabelPillBackgroundColor
feat: add DotGapPercent to the parliament chart, so the space between the seat dots is settable
feat: add TickPosition and NeedleColor to the gauge, so the ticks sit outside or inside and the needle color is settable
feat: add ValueTextSize, LabelTextSize, and TextOffset to the gauge, so the center text sizes and the distance from the needle are settable
fix: move the semicircle center text clear of the needle, hide the inside tick labels that would cross it, and grow the viewBox with the offset and the larger text, so nothing clips
fix: keep the Progress percent label on a pill by default through LabelBackgroundColor, size it through LabelTextSizeClass, and raise the default track height
fix: keep the percent label off an indeterminate Progress and report the clamped value in its aria-valuenow
fix: skip the last tick of a full-circle gauge, so the min and max labels never draw on the same point
fix: build the static Progress fill width from the bare percent, so the label affixes cannot break it
fix: stop an older CollapsibleText truncation run from overwriting a newer one
fix: resolve the DateTimePicker timezone offset at the selected wall-clock time and reject impossible dates
fix: key the sunburst leaves by the category and child lengths, so names with slashes never collide
fix: lowercase the CollapsibleText toggle labels by default and let ExpandIcon and CollapseIcon set each state icon on its own
refactor: rename the CollapsibleText IconLeft and IconRight to FlankIconLeft and FlankIconRight, so the flanking icons are distinct from the toggle icons
docs: title every general visual example Appearance, merge the Donut and Donut Center Label examples into one panel, add a DateTimePicker hints example, show the vertical Tabs bounds and MaxVisibleTabs as separate options, and set the demo version to the newest release
test: cover the gauge text sizes and offset, the full-circle tick count, the static Progress width with affixes, the slice label pill, the chart gaps, the CollapsibleText icons, and the DateTimePicker DST offset
fix: keep the CollapsibleText truncation measured when the computed line height is normal, observe the text width, and cut words without a backtracking regex
fix: reject an out-of-bounds DateTimePicker day draft, keep Home and End on the focused week, and swap same-day datetime ranges by time
fix: key each MultiColumnRepeatableFieldset row by a stable identity, so nested state follows a moved row
test: cover the normal CollapsibleText line height and the DateTimePicker Home and End focus
fix: keep the trailing word when a CollapsibleText cut lands on whitespace
fix: clamp an out-of-bounds DateTimePicker boundary day to the valid time and keep a chosen time when no date is set
fix: keep the repeatable fieldset default when a NewRowFunc cell is undefined

0.3.1 - 2026/10/16
feat: add the CollapsibleText with a line limit, an inline Show more affordance right after the ellipsis, flanking icons, and a size scale that also covers the affordance
feat: add the progress chart type with threshold colors, min-max rescaling, an indeterminate animation, a percent label, and a one-way bound value path
feat: add the horizontal bar and pie chart types; a pie is a donut with no hole
feat: add the gauge chart type with colored bands, a semicircle mode, a center label, and custom track and needle colors
feat: add the radial bar chart type, a circular bar chart that grows each category from the donut hole to the outer edge
feat: add the waffle chart type with a configurable cell grid, exact cumulative tiling, and per-category colors
feat: add the sunburst chart type, a two-level hierarchy of a category ring and a child ring with per-category colors
feat: add the parliament chart type, a semicircle of one seat dot per value across concentric rows in contiguous party blocks
feat: add the DateTimePicker for date, time, and datetime values, with range selection, bounds, locale week and format, keyboard day navigation, and a typed ISO fallback
feat: add the MultiColumnRepeatableFieldset with text, number, select, and checkbox cells rendered through the InputField, SelectInput, and CheckboxInput components, a shared size, text case, and dropdown surface, add, duplicate, move, and remove actions, per-row validation, an empty state, and a JSON hidden input
feat: paint the invalid state on the InputField and the SelectInput through IsInvalidOneWayStatePath, matching the CheckboxInput and the DualSelectInput
refactor: rename the Donut chart settings group to Slices, a name that covers the donut, pie, radial bar, sunburst, parliament, and waffle types, and rename the center label types to ChartCenterLabel*, keeping the donut as one type constant among the variations
feat: draw the percentage of each radial bar at its midpoint and of each sunburst arc at its centroid, with Slices.SliceLabelColor and Slices.IsSliceLabelHidden controlling the new labels
feat: add DotShape and DotSizePercent to the parliament chart and CellShape and CellGapPercent to the waffle chart, so both control the shape and the size of their dots
feat: add ArcThickness, NeedleLength, NeedleThickness, PivotRadius, TickCount, TickColor, TickLabelColor, ValueColor, and LabelColor to the gauge, and move the full-circle value and label below the pivot so the needle never crosses the text
feat: add MinWidthClass, MaxWidthClass, MinHeightClass, and MaxHeightClass to the progress chart, replacing WidthClass, and add IsStriped with StripeColor plus LabelPrefix and LabelSuffix
fix: drop the progress label background by default and take the label affixes into the bound percent, so the label never reads wider than the bar
feat: add HintValue and the hint display settings to the DateTimePicker, mirroring the InputField
feat: add the DateTimePickerStyle group for the field and every calendar day state, and render the calendar navigation, the toggle, and the range inputs through the library Button, which gains AriaExpandedOneWayStatePath
feat: show the DateTimePicker range mode as two inputs, one per side, each editable and typed independently, replacing the start-end toggle
feat: add Checkbox and Select style groups and the NewRowFunc row factory to the MultiColumnRepeatableFieldset, so callers customize the cells and seed new rows with distinct values
fix: pass the bound state values into the DateTimePicker data factory, so the picker seeds its drafts from the paths instead of reading them before Alpine creates the state
test: cover the new components with unit and browser specs
docs: update the readmes, the contexts, the feature map, and the changelog
chore(docs): regenerate the demo page
chore: align the demo module Go version with the library module

0.3.0 - 2026/10/15
feat: add the CronSchedule with a predefined-schedule dropdown, a five-field custom builder, per-field validation, and a plain-words preview
feat: add the DualSelectInput, a select and a value input under one label and one border, where the select half opens the shared custom dropdown and the value half carries a darker background
feat: add style groups to the new controls: Field on the DualSelectInput, and Field plus Preview on the CronSchedule
feat: add the Trigger style group, SelectedIconColor, and the dropdown border and radius to the SelectInput, which now shares the custom dropdown keyboard flow through the toolset controller
fix: reserve the floating action width from the resolved button size, so a large action never covers the TextArea content or the vertical InlineCheckboxGroup labels
fix: hide the TextArea clear action on a read-only field, so a read-only field never mutates its bound state
fix: reset the TextArea negative top margin when it is the first child, so its legend is never clipped by a scroll container
fix: let the arrow keys move between the unnamed dropdown options, so the SelectInput and the DualSelectInput navigate in every browser, not only where an unnamed radio happens to group
test: cover the new controls with unit and browser specs
test: cover the unnamed preset arrow navigation in the CronSchedule
test: add behavior specs for the Alert, the Tag, the Sidebar, the InlineRadioGroup, and the JSON Ajax failure paths
test: remove the geometry-only and duplicate specs, and assert exact output in the Minifier test
test: add the Gremlins mutation runner with a per-feature efficacy and coverage floor, and kill the survivors across the control, display, form, and structural packages
test: add the fatal latency budget to the golden metrics
chore: raise Go to 1.27.2 and the staticcheck and golangci-lint builds to match
docs: update the readmes, the contexts, the feature map, and the changelog
docs: record the mutation scope and the behavior-only specs
chore(docs): regenerate the demo page

0.2.9 - 2026/10/14
feat: add the action states to the Button for a click promise or a form submission, with the pending label, the double-submit guard, and the result
feat: let the Button action states take a per-state icon and a pending icon animation through PendingIcon, SucceededIcon, FailedIcon, and PendingIconAnimation, and add the uiToolset.Animation* constants
feat: add the NumberRangeInputField with a draft that commits clamped and snapped, and a responsive slider
refactor!: split the RangeSlider settings into Thumb, ThumbUpper, and Track, replacing the flat ThumbUpper* fields
feat: let the NumberRangeInputField take the RangeSlider thumb and track appearance through Thumb and Track
feat!: remove the DualNumberRangeInputField; a caller pairs two NumberRangeInputFields
feat: add the FileUploadInput with drop and pick, limits, removal, and per-file HTMX upload progress
feat: take the FileUploadInput AcceptedTypes as a slice and add its size scale and Zone, Row, Progress, and Rejected style groups
feat: add the Chart with line, area, bar, and donut types on plain Vega, with settings per axis, series, legend, and tooltip, color tokens, and stacking
feat: add the Chart Tooltip.ContentFunc to render the tooltip from a global JS function
feat: add the donut center label to the Chart with its display mode, size, colors, and value suffix
refactor: split the chart type-specific options into ChartCartesianSettings and ChartDonutSettings
refactor: move the chart JSON tags onto the private wire structs and off the public settings
refactor: rename the chart RowsRetentionLimit to MaxRows, SurfaceColor to GapColor, and the YAxis DomainMin and DomainMax to MinValue and MaxValue
fix: normalize the probed chart colors to sRGB so the gradient fill works on any token color
fix: fall back to a readable color when an axis, surface, or crosshair token does not resolve
fix: stop the chart init after a destroy during the color probe wait
fix: clamp the bar and area baseline to the Y domain so the marks stay inside the plot
fix: clear the chart hover signal and hide the tooltip when the rows are replaced
fix: reset the FileUploadInput drag depth when the form reset clears the entries
fix: release the File object of an uploaded FileUploadInput entry and keep its row for display
fix: keep an uploading FileUploadInput entry when a single-file replacement picks a new file
feat!: load only Vega in HeadTagsVega and drop Vega-Lite and vega-embed
test: cover the new components with unit and browser specs
docs: update the readmes, the contexts, the feature map, and the changelog
chore: ignore the Sonar S2699 rule on the Playwright specs that assert with expect.poll
chore: ignore the Sonar S2245 rule on the demo pseudorandom data generator
chore(docs): regenerate the demo page

0.2.8 - 2026/10/12
feat: add the carousel and data table refresh region templates for lean refresh responses
feat: load the demo advanced examples on first open
feat: add the local demo server script
fix: run Lightpanda only for selections that use it
fix: report the local demo server ready only when the launched server answered
fix: emit the required attribute from the TextArea when IsRequired is set
fix: disable the SearchableSelectInput controls when its disabled path is truthy
fix: mark the advanced example panel load promise as intentionally unawaited
fix: wait for the demo server to answer on reuse and to exit on stop
fix: disable the remaining SearchableSelectInput controls while its disabled path is truthy
test: run the fast UI suites on Lightpanda and tag engine-dependent specs with @browser
chore: mark the generated demo docs with linguist-generated
docs: update the readmes, the contexts, the feature map, and the changelog
chore(docs): regenerate the demo page

0.2.7 - 2026/10/09
feat: add the IsFirstItemOpen option to the Accordion
fix: hide the FilterBar chip row while no filter is active
fix: default the Toast surface to neutral and ring the tone color
fix: soften the Toast background to neutral-800/90
feat: add a Radius option to the FilterBar chip style
fix: default the Button radius to rounded-md
feat: add the FloatingButton and render the TextArea actions with it
feat: add select-all and deselect-all floating actions to the InlineCheckboxGroup
docs: update the readmes, the contexts, the feature map, and the changelog
chore(docs): regenerate the demo page
fix: build the inline checkbox group values literal with encoding/json
fix: skip disabled and repeated values in the inline checkbox group select-all

0.2.6 - 2026/10/09
feat: add the FilterChipStyle to the FilterBar and forward it from the DataTable and Carousel
feat: render the PasswordInput action buttons with the Button component and add tooltips
feat: tint the Toast surface by its type
fix: default the Tag radius to rounded-md
fix: end the password clipboard toast with an exclamation mark
refactor: join the class tokens with the shared NonEmptyClassJoiner instead of the concat loops
feat: add the vertical orientation to the InlineRadioGroup
feat: add the InlineCheckboxGroup with horizontal and vertical orientations
feat: add the SearchableSelectInput with a local filter box, multi-select mode, clear button, No matches row, max-height list, and an optional tag display with typed custom values
feat: add the RemoteSearchableSelectInput with debounce, minimum query length, stale-response discard, and loading, empty, and error states
feat: add the PasswordInput with a reveal toggle, a configurable random password generator, and a strength meter
feat: accept length and character-class options in the random password toolset
feat: add an AffixRightComponent slot and an InputTypeExpression to the InputField
refactor: share the select dropdown open-upward decision in the toolset
feat: render the demo examples side by side with their usage, and keep an explicit stacked variant for wide examples
fix: paint every form dropdown above the data table sticky header
fix: keep the data table root from clipping a child dropdown, and round the scroll container top when the table body sits first
fix: emit the dropdown background default as a literal class so a static stylesheet build keeps it
feat: add StickyHeaderBackgroundColor and ItemsPerPageDropdownBackgroundColor to the DataTable and DropdownBackgroundColor to the Pagination
feat: default the data table sticky header to a blurred translucent surface
test: cover the new form components with unit and browser specs, and add a searchable filter performance budget
docs: document the new form components in the form readme and the feature map
chore(docs): regenerate the demo page
fix: pick each random password character from an unused position
feat: add a MaxVisibleOptions cap to the inline checkbox and radio groups
fix: give the password input actions a transparent surface and split the strength criteria into columns
fix: make the searchable select option row readable and match its tag chips to the Tag component
fix: repair the searchable select label cache, clear control, and remote request state
refactor: share the searchable select option row and dropdown between the local and remote variants
fix: truncate the demo sidebar labels
fix: show a valid tags icon in the demo
fix: read the remote demo query parameter by name
docs: document the inline group cap and the searchable fixes in the form readme and context
feat: add dropdown height and max visible option controls to the select inputs and repair the searchable option and focus states
feat: add clipboard copy, square actions, and strength color settings to the password input
fix: stack the demo card header and let the usage code wrap
fix: wrap the inline group examples in the standard demo card
fix: render the filter chip as a label with a value bubble
fix: lower the data table sticky header opacity
BREAKING: unify the border radius tokens and the token resolver in the toolset
docs: update the readmes, the contexts, the feature map, and the changelog
chore(docs): regenerate the demo page
BREAKING: move the fixed-value style tokens into the toolset
docs: update the readmes, the feature map, and the changelog
chore(docs): regenerate the demo page
BREAKING: merge the MultiSelectInput into the SelectInput
fix: render the filter bar chips with the small tag size and the 3xl radius
feat: add a boxed action button style to the password input
feat: add hover feedback to the checkbox box
docs: update the readmes, the contexts, the feature map, and the changelog
chore(docs): regenerate the demo page
fix: give each select input option checkbox a unique id
fix: open the select dropdown upward only when it fits above the field
fix: list the full record count as a page size choice in the carousel tooltip demo
fix: list all six planets in the inline checkbox group demo
test: assert the exact filter chip value and the data table dropdown alpha
feat: add InitialOptions to the RemoteSearchableSelectInput so a bound value shows its label before the first request
docs: update the readmes, the contexts, the feature map, and the changelog
chore(docs): regenerate the demo page
fix: round the filter bar chips with the xl radius and widen the closable extra small tag padding

0.2.5 - 2026/10/07
BREAKING: move the refresh URL builder, the fragment fetcher, and the refresh lifecycle helpers under UiToolset.ServerFragmentRefreshComponent
refactor: share the refresh settings, event wiring, error handling, and cleanup between the carousel and the data table
refactor: rename the shared refresh files and helpers so each name states its subject
test: share the filter settings assertion between the carousel and the data table tests
test: gather the ring and the padding resolver cases in one table each
fix: use the safer bash conditional syntax in the test runners
fix: mark the demo file serve promise as ignored
fix: render the derived carousel and data table id on the component root
fix: resolve the value bubble ring classes from the resolved ring color so an upper-only color renders
fix: fail the carousel htmx refresh when the response does not replace the pagination region
fix: separate the component id hash parts so two different part boundaries cannot collide
fix: reposition the tooltip on a viewport change without revealing it
BREAKING: replace the IsHeaderSticky setting with IsHeaderStatic and pin the data table header by default
BREAKING: replace the IsSearchBoxFullWidth setting with IsSearchBoxCompact and render the search box full width by default
feat: add min and max width and height classes and a max visible rows setting to the data table viewport
feat: add a max visible tabs setting to the tabs component
fix: bind the alert title icon state path classes
fix: keep a date filter input inside its range editor column
feat: forward the tooltip width and height caps through every hint-bearing field
feat: add an icon-left example to the input field demo
feat: add min and max width and height caps to the shared tooltip through TooltipSurfaceSettings
feat: add a magnifier icon to the default carousel and data table search boxes
feat: add an optional leading icon to InputField
fix: clip the carousel item wrapper so a narrow item cannot paint into the track gap
fix: keep the arrow hover feedback when a custom arrows background color is set
fix: size the carousel arrows as fixed squares so they render circular instead of tall
BREAKING: rename ButtonTooltipPosition* and CarouselItemTooltipPosition* to the shared uiToolset.TooltipPosition* constants
feat: render the InputHint tooltip through the shared toolset tooltip so a scroll container or a modal cannot clip it
feat: add the CarouselItemTooltip component with text or component content, placement, and compact-ring settings
feat: add the carousel component with responsive items per view, prev/next arrows, dot indicators, swipe, and optional autoplay with pause-on-hover
feat: add the server pagination and the filter bar to the carousel
feat: add the surface, arrow, dot, and item styling to the carousel
feat: add a top or bottom position to the carousel search box
feat: share the refresh request builder and the filter-value, page-size, query-param, and debounce resolvers across the structural components
refactor: rename the shared refreshQuery files and helper to refreshRequest so the name states the request they build
refactor: rename the DataTableAlignment type to TextAlignment and add HorizontalAlignment so the search box no longer borrows a text type
refactor: replace the CarouselPageSize and DataTablePageSize types with one shared ItemsPerPage type
refactor: name the shared pagination resolvers itemsPerPage and call them directly so the settings structs drop their identical delegating methods
refactor: move the border radius, shadow, ring, padding, gap, and background, text, and border color token resolvers into the toolset and call them from the structural and display components
refactor: name the carousel prev/next buttons arrows and group the items-per-view breakpoints in one settings struct
refactor: derive the carousel and data table id from a stable hash of their identity inputs so the id holds across refreshes, and keep the render counter for the tabs and the accordion
refactor: name the shared component id helpers by the id they build so their files state their purpose
refactor: keep the alignment types in one structural file and share the refresh fragment fetch between the carousel and the data table
refactor: gather the demo output generation as methods on one type and name the conditional write by the action it performs
refactor: add the shape, ring thickness, and compact ring token resolvers and align the border radius token with the class it names
refactor: move the shared hover tooltip into the toolset so the Button, the CarouselItemTooltip, and the InputHint render one mechanism
refactor: turn the select dropdown into an Alpine data component so the open-direction decision stops being a global UiToolset helper
refactor: attach the tooltip scroll and resize listeners only while the tooltip is visible
refactor: delay the tooltip reveal so a passing pointer does not flash it
refactor: render the tooltip through TooltipSurfaceSettings so the size caps travel with the surface
feat: refresh the carousel through htmx when it is present, with the pagination swapped out of band
chore: write the demo page and the refresh assets only when their content changed
fix: read the carousel swipe from the pointer events alone so touch input works
fix: pause the carousel autoplay on hover only when the setting is set
fix: swap the carousel track and pagination together so the totals stay current
fix: discard a stale carousel refresh and keep the filter bar outside the swapped region
fix: apply the lg border-radius token on the carousel surface and item wrapper
fix: keep the default outside carousel arrows on the light background
fix: position the inside carousel arrows with left and right classes instead of an inline style
fix: default the carousel border radius to the class its md token produces
fix: fail the carousel refresh when the response carries no pagination region
fix: read the settings script from the component root so two components with the same query template keep their own settings
fix: swap the carousel pagination only into the component that refreshed
fix: seed no filter in the demo carousel and describe the server example as paging only
test: cover the carousel resolvers, the shared style token and id prefix helpers, the rendered track, the touch swipe, the settings script placement, the pagination swap target, and the accessibility
docs: document the carousel in the structural readme and the feature map
chore(docs): regenerate the demo page

0.2.4 - 2026/10/01
feat: add the tabs component with horizontal and vertical tab headers
feat: add the badge count and the URL-hash syncing to the tabs
feat: add the tab side, the icon position, the surface and content customization, the badge styling, the size constraints, and the alignment to the tabs
test: cover the tabs expression builders and the rendered tab behavior
docs: document the tabs component in the structural readme and the feature map
chore(docs): regenerate the demo page

0.2.3 - 2026/09/30
feat: add the track tooltip to the range slider
feat: add the value bubble display mode to the range slider
feat: label the page strip from one without changing the bound state
feat: make the page number zero-based across pagination and the data table
fix: keep the button tooltip state from aborting on a second embed
fix: hold the cloak loading screen until Alpine finishes initializing
fix: keep the track tooltip preview on the step grid
feat: animate the modal size transition
feat: fade the loading overlay in and out
test: cover the track tooltip, the value bubble, the one-based labels, the modal resize, and the loading overlay markup
test: share the track tooltip hover helper across the slider specs
docs: document the zero-based page number in the component readmes
docs: add the favicon to the demo page
docs: cover the demo page from the first paint with the cloak loading screen
chore(docs): regenerate the demo page

0.2.2 - 2026/09/22
feat: add the button tooltip in the fixed body layer
fix: always render the button type attribute
refactor: render each embedded state script once per page
docs: bind the input field hint demos to Alpine state
docs: bind the affix width demo to Alpine state
docs: bind the sizes and label case demos to Alpine state
refactor: split the demo page into one templ file per component
fix: show the loading overlay while a request is in flight
test: assert the runner CLI contract and cap the test processes
test: assert rendered behavior across the component specs
docs: document the new components in the package readmes
feat: add the text case values and class resolver to the toolset
feat: add the text case setting to the components
feat: scale the input field with its affixes and floating label
feat: add the change callback to the multi select input
fix: center the hint icon on the field box
feat: add multi value support to the filter bar
feat: repeat multi value filters in the refresh query
feat: hide the pagination on a single page
feat: pass the filter and pagination options through the data table
feat: default the modal resize range to medium through near-full
feat: size the modal width and height from viewport percentages
refactor: split the modal resize into separate enlarge and reduce controls
refactor: rename the modal Size to InitialSize and AvailableSizes to PossibleSizes
refactor: move the demo section layout into one shared template
test: cover the sidebar dynamic classes builder and the accordion cutout
refactor: extract the sidebar dynamic classes builder into Go
fix: stop the sidebar float classes from reading an empty attachment path
fix: bind the sidebar demo collapse state to the shared sidebar content
feat: show the accordion item content as a cutout of the parent surface
docs: state the alert title and description raw-html contract
docs: separate the demo live-state readouts from their components
docs: stack the demo meta blocks and put the live example beside them
test: cover the card and page headings with structural specs
test: cover the confirmation dialog presets and type-to-confirm gate
test: cover the modal viewport percentage sizes
docs: show the page headings, card, confirmation dialog presets, and near-full modal in the demo
feat: add the delete and critical type-to-confirm gate to the confirmation dialogs
feat: add the confirm, warning, critical, and delete confirmation dialog presets
feat: make the modal size scale a coupled viewport percentage and add the xxl size
feat: add the card with header block, middle and footer slots, and surface settings
feat: add the page heading with page and section levels
docs: record the v0.2.2 feature entries in the changelog
test: raise the color contrast baseline to 84
test: register the form and display unit test nodes
test: rename the assertion messages to PascalCase
docs: show the checkbox error state and tag variants in the demo
feat: add the tag tiny size, bound inner value, and border-rendered rings
feat: add the checkbox input error state
docs: document the demo server start and stop for agent-browser
test: raise the select dropdown open golden baseline to 50ms
test: assert the stale refresh outcome without request counts
docs: record the pending entries in the changelog
refactor: namespace the button tooltip state methods
feat: add the modal viewport size constraints and rename IsHeightContentSized
feat: refine the confirmation dialog sizing and alignment
refactor: serve the data table refresh from one json asset
chore(docs): regenerate the demo page
fix: center the demo readout text in its box
fix: serve the demo files with a no-store cache header
test: hold the stale refresh in flight before superseding it
test: drive the data table fragment spec from component state
docs: record the pending entries in the changelog
chore: exclude the generated files from sonar
fix: derive the select options script id per instance
feat: add the loading overlay id setting
fix: render the radio input for its label
test: deduplicate the modal specs and drop the terminal content id
test: use double brackets in the shell assertion helpers

0.2.1 - 2026/09/18
fix: serve demo files only from canonical paths under the docs root
fix: label inputs and textareas even when an input id is set
test: wait for the data table refresh before asserting the error is hidden
fix: run the browser specs without npx
fix: reject demo requests that escape the docs root
fix: use a strong hash for the demo asset cache
fix: abort superseded data table refreshes
fix: close the modal on a backdrop press, not a panel drag
fix: lowercase the state-bound tag labels
fix: label form inputs and textareas for screen readers
fix: label the demo radios and drop the duplicate modal id
test: exclude structural specs from the form and cross-browser suites
docs: show the RegisterAlpineState callback in the toolset README
feat: render a default search box in the data table
refactor: rename the data table query url template setting
refactor: rename the data table column render callback to CellRenderer
refactor: rename the data table items per page size choices setting
refactor: derive the data table id from its configuration only
refactor: rename the filter settings type field to kind
refactor: move the filter bar expressions to an alpine state
feat: add an aria label setting to the button
chore: adopt biome for JavaScript, CSS, and SVG lint and formatting
docs: box the live example state readouts in the demo
feat: add data table row and column styling, search box alignment, and checkbox shape, size, and color settings
fix: keep the checkbox and toggle switch label at its content width
refactor: suffix the data table row callback fields with resolver
refactor: prefix the data table initial state settings with initial
docs: capitalize the data table advanced example titles
feat: add checkbox input with shapes, sizes, colors, and indeterminate state
fix: use the checkbox input for the data table row selection
fix: open the select input dropdown upward when there is no room below
fix: compact the pagination buttons and keep extra small icon buttons at 24px
feat: add a data table header text case setting and lowercase the sortable headers
fix: apply the select input size setting and compact the items per page control
docs: order the demo components alphabetically and label the sidebar sections
refactor: return errors from the demo generator and name its artifacts
fix: run the modal close callback on a backdrop click
fix: stop the backdrop click from closing an uncloseable modal
docs: split the README into one README per package
docs: state the data table server requirement in the demo and README
fix: serve the requested page in the data table demo
fix: show page numbers with the current page marked in pagination
fix: scale the tag remove icon and show one sort icon per table header
fix: lowercase buttons, labels, and table headers and shorten form controls
test: exercise table filters, search, and page numbers end to end
docs: describe the structural components in the context files
feat: add data table with server-driven refresh
feat: add filter bar with removable chips
feat: add pagination
feat: add removable tag variant
refactor: move sidebar to the structural package

0.2.0 - 2026/09/16
fix: restrict the demo asset proxy to approved hosts
refactor: remove the unused selectInput InputId setting
feat: normalize range slider initial two-way state
test: bound demo proxy retries and survive asset fetch failures
docs: describe the demo asset proxy in the context files
test: serve demo assets from a local cache to stop CDN stalls
fix: sync range slider values and make select and text area controls accessible
test: add range slider drag specs
fix: make range slider thumbs draggable
test: add hint accessibility specs
fix: make form hint tooltips keyboard and touch accessible
feat: add hints to TextArea
docs: add hint examples to the demo
fix: escape selectInput option values and run OnChangeFunc on change
test: add range slider control specs and register the control suite
feat: add range slider tick marks and accessible thumb names

0.1.9 - 2026/09/15
fix: set the demo document language to English
fix: reject invalid inputs and count concurrent requests in jsonAjax
test: add jsonAjax specs and start the demo server only when a suite needs it
test: fail the performance check when a golden budget has no result
feat: add label position setting to ToggleSwitch
fix: drop top margin that misaligned InlineRadioGroup with sibling form controls
fix: rescale TextArea heights to steps of 12 and soften the large size font
fix: align TextArea action icons with the text inset and widen the gutter so lines clear them
docs: replace goreportcard badge with sonar quality gate in README and demo
docs: bump demo sidebar version label to 0.1.9
chore: update go and deps
chore: pin tool versions in mise
feat: display liaison response messages in toast
docs: add consumer skill file
test: add tests.sh suite with Playwright behavioral specs for form components and axe ratchet
test: add golden performance budgets with click-to-final-state latency specs

0.1.8 - 2026/08/04
feat: add ToggleSwitch with configurable styles and Alpine bindings
docs: expand ToggleSwitch and component usage examples
fix: scope hint tooltips and accordion groups
fix: preserve separate FormData values for array-bound ToggleSwitch
fix: serialize MultiSelectInput demo state as valid JavaScript

0.1.7 - 2026/07/27
chore: bump go and templ deps
chore: update templ generated files to v0.3.1020
feat: selectInput hint display modes (tooltip and description)
feat: multiSelectInput
feat: toast AutoDismissSeconds setting (defaults to 10s, was 4s)
docs: add development build instructions

0.1.6 - 2026/03/16
fix: ensure createRandomPassword meets password VO requirements
chore: update go and deps
chore: update templ to v0.3.1001

0.1.5 - 2025/06/07
feat: max width setting for alert
fix: allow html in alert title and description
chore: update templ to v0.3.898

0.1.4 - 2025/06/07
feat: alert
feat: button IsVisibleOneWayStatePath setting

0.1.3 - 2025/06/05
feat: modal resize and close functions

0.1.2 - 2025/06/05
feat: javascript toolset
feat: esbuild-based minifier

0.1.1 - 2025/06/05
fix: increase bg opacity on button hover
fix: invert closeable and resizable logic on modal

0.1.0 - 2025/06/04
feat: add isResizable to modal
fix: modal padding
chore: update templ to v0.3.894

0.0.9 - 2025/06/03
feat: modal
feat: alpine state for button icons
chore: update templ to v0.3.887

0.0.8 - 2025/05/27
feat: add cloak loading
fix: add suffix seconds to loading overlay duration

0.0.7 - 2025/05/27
feat: add vega to import
feat: add alpine intersect to import
fix: add missing z-index to toast

0.0.6 - 2025/05/27
feat: loading overlay

0.0.5 - 2025/05/26
feat: toast
fix: show sidebar collapse button only on hover

0.0.4 - 2025/05/23
feat: add wrapper to sidebar
fix: sidebar scroll bar width

0.0.3 - 2025/05/23
feat: sidebar
fix: textarea and input field text color replacement
fix: hide focus outline on input and textarea on Firefox

0.0.2 - 2025/05/17
feat: add mozilla fonts
chore: update deps

0.0.1 - 2025/05/09
feat: initial release
```
