import { openExamplePanel } from "../../examplePanel.js";
import { expect, test } from "../../fixture.js";

const demoSection = "#data-table-demo";

test.describe("DataTable advanced examples @structural", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto("/index.html#data-table-demo");
  });

  test("@browser rows configuration renders a named selection column", async ({
    page,
  }) => {
    const target = await openExamplePanel(
      page,
      demoSection,
      "Rows Configuration",
    );
    const rowCheckbox = target.locator("tbody input[type=checkbox]").first();

    await expect(target.locator("tbody input[type=checkbox]")).toHaveCount(4);
    await expect(rowCheckbox).toHaveAttribute("aria-label", "alpha");

    const box = rowCheckbox.locator("xpath=following-sibling::span[1]");
    await rowCheckbox.click();
    await expect
      .poll(() =>
        box.evaluate((element) => getComputedStyle(element).borderTopColor),
      )
      .toBe("rgb(16, 185, 129)");
  });

  test("filters panel starts with its chip", async ({ page }) => {
    const target = await openExamplePanel(page, demoSection, "Filters");
    const chip = target.locator(
      'span:has(button[aria-label="Remove Status filter"])',
    );

    await expect(chip).toBeVisible();
    await expect(chip.locator("span").last()).toHaveText("running");
  });

  test("@browser search box panel binds the starting query", async ({
    page,
  }) => {
    const target = await openExamplePanel(page, demoSection, "Search Box");
    const searchInput = target.locator("input[name=search]");

    await expect(searchInput).toHaveValue("alpha");
    const alignmentRow = searchInput.locator(
      "xpath=ancestor::div[contains(@class, 'flex-1')][1]",
    );
    const searchBoxFrame = searchInput.locator(
      "xpath=ancestor::div[contains(@class, 'w-72')][1]",
    );
    const [rowBox, frameBox] = await Promise.all([
      alignmentRow.boundingBox(),
      searchBoxFrame.boundingBox(),
    ]);
    expect(
      Math.abs(frameBox.x + frameBox.width / 2 - (rowBox.x + rowBox.width / 2)),
    ).toBeLessThanOrEqual(2);
  });

  test("header action button runs and the panel counts it", async ({
    page,
  }) => {
    const target = await openExamplePanel(page, demoSection, "Header Actions");
    const syncButton = target.locator("button").filter({ hasText: "Sync" });

    await syncButton.click();
    await syncButton.click();

    await expect(
      target.getByText("Header action clicks:").first(),
    ).toContainText("Header action clicks: 2");
  });

  test("bulk action appears only after a row is selected", async ({ page }) => {
    const target = await openExamplePanel(page, demoSection, "Bulk Actions");
    const archiveButton = target
      .locator("button")
      .filter({ hasText: "Archive" });

    await expect(archiveButton).toBeHidden();
    await target.locator("tbody input[type=checkbox]").first().click();
    await expect(archiveButton).toBeVisible();
    await expect(target.locator("p[aria-live=polite]")).toHaveText(
      "1 row selected",
    );
  });

  test("@browser the filter dropdown escapes the table surface when the body is squeezed", async ({
    page,
  }) => {
    const target = await openExamplePanel(page, demoSection, "Filters");
    const table = target.locator("#data-table-demo-filters");
    await table.locator("[data-ui-data-table-scroll]").evaluate((element) => {
      element.style.maxHeight = "10px";
    });
    await table.evaluate((element) =>
      element.scrollIntoView({ block: "start" }),
    );
    await table.locator("fieldset [role=button]").first().click();

    const dropdown = table.locator("fieldset ul").first();
    await expect(dropdown).toBeVisible();
    const visibility = await dropdown.evaluate((element) => {
      const root = document.getElementById("data-table-demo-filters");
      const lastOption = element.querySelector("li:last-of-type");
      const lastOptionRect = lastOption.getBoundingClientRect();
      const hit = document.elementFromPoint(
        lastOptionRect.left + lastOptionRect.width / 2,
        lastOptionRect.top + lastOptionRect.height / 2,
      );
      return {
        escapesRoot:
          element.getBoundingClientRect().bottom >
          root.getBoundingClientRect().bottom,
        lastOptionHittable: Boolean(hit?.closest("ul")),
      };
    });
    expect(visibility.escapesRoot).toBe(true);
    expect(visibility.lastOptionHittable).toBe(true);
  });

  test("@browser a dense table tooltip does not add a scrollbar to the table", async ({
    page,
  }) => {
    const target = await openExamplePanel(
      page,
      demoSection,
      "Density and Header Text Case",
    );
    const denseTable = target.locator("#data-table-demo-dense");
    const scroller = denseTable.locator("[data-ui-data-table-scroll]");
    const actionButton = denseTable
      .locator("tbody tr")
      .first()
      .locator("button")
      .first();
    const overflow = () =>
      scroller.evaluate((element) => ({
        horizontal: element.scrollWidth - element.clientWidth,
        vertical: element.scrollHeight - element.clientHeight,
      }));

    await expect.poll(overflow).toEqual({ horizontal: 0, vertical: 0 });

    await actionButton.scrollIntoViewIfNeeded();
    await actionButton.hover();

    await expect(
      page.locator('body > div[x-ref="tooltip"]:visible'),
    ).toHaveCount(1);
    await expect.poll(overflow).toEqual({ horizontal: 0, vertical: 0 });
  });

  test("@browser the sticky header caps the viewport to the configured rows", async ({
    page,
  }) => {
    const liveTable = page.locator("#data-table-demo-table");
    const liveViewport = liveTable.locator("[data-ui-data-table-scroll]");
    const geometry = () =>
      liveViewport.evaluate((element) => {
        const headerCell = element.querySelector("thead th");
        const firstRow = element.querySelector("tbody tr");
        const rowHeight = firstRow.getBoundingClientRect().height;
        return {
          visibleRows: Math.round(
            (element.clientHeight - headerCell.getBoundingClientRect().height) /
              rowHeight,
          ),
          scrolls: element.scrollHeight > element.clientHeight,
          headerPosition: getComputedStyle(headerCell).position,
        };
      });

    await expect.poll(geometry).toEqual({
      visibleRows: 4,
      scrolls: true,
      headerPosition: "sticky",
    });

    const target = await openExamplePanel(page, demoSection, "Static Header");
    const staticTable = target.locator("#data-table-demo-static");
    const staticGeometry = await staticTable
      .locator("[data-ui-data-table-scroll]")
      .evaluate((element) => {
        const headerCell = element.querySelector("thead th");
        return {
          headerPosition: getComputedStyle(headerCell).position,
          scrolls: element.scrollHeight > element.clientHeight,
        };
      });
    expect(staticGeometry.headerPosition).toBe("static");
    expect(staticGeometry.scrolls).toBe(true);
  });
});

test.describe("DataTable load more @structural", () => {
  const loadMoreTable = "#data-table-demo-load-more";
  test.beforeEach(async ({ page }) => {
    await page.goto("/index.html#data-table-demo");
  });

  test("@smoke load more appends rows and stops when hasMore is false", async ({
    page,
  }) => {
    const panel = await openExamplePanel(page, demoSection, "Load More");
    const table = panel.locator(loadMoreTable);
    const rowNames = table.locator("tbody tr td:nth-child(1)");
    await expect(rowNames).toHaveCount(5);
    await expect(rowNames.first()).toHaveText("alpha");
    const loadMoreButton = table.getByRole("button", { name: "Load more" });
    await expect(loadMoreButton).toBeVisible();

    for (const expectedCount of [10, 15, 20, 25]) {
      await loadMoreButton.click();
      await expect(rowNames).toHaveCount(expectedCount);
    }
    await expect(rowNames.last()).toHaveText("yankee");
    await expect(loadMoreButton).toBeHidden();
    await expect(table.locator("p[role=status]")).toHaveText("All rows loaded");
  });

  test("@smoke a failed load more keeps rows and shows a local retry", async ({
    page,
  }) => {
    const panel = await openExamplePanel(page, demoSection, "Load More");
    const table = panel.locator(loadMoreTable);
    const rowNames = table.locator("tbody tr td:nth-child(1)");
    let shouldFail = true;
    await page.route(/^.*dataTableDemoLoadMoreFragments.*$/, (route) => {
      if (shouldFail) {
        shouldFail = false;
        return route.fulfill({ status: 500, body: "server error" });
      }
      return route.continue();
    });

    await table.getByRole("button", { name: "Load more" }).click();
    await expect(table.getByRole("alert")).toBeVisible();
    await expect(table.getByText("Could not load more rows.")).toBeVisible();
    await expect(rowNames).toHaveCount(5);

    await table.getByRole("button", { name: "Retry" }).click();
    await expect(table.getByRole("alert")).toBeHidden();
    await expect(rowNames).toHaveCount(10);
  });

  test("@browser changing a filter resets rows and drops the cursor", async ({
    page,
  }) => {
    const panel = await openExamplePanel(page, demoSection, "Load More");
    const table = panel.locator(loadMoreTable);
    const rowNames = table.locator("tbody tr td:nth-child(1)");
    const refreshUrls = [];
    page.on("request", (request) => {
      if (request.url().includes("dataTableDemoLoadMoreFragments")) {
        refreshUrls.push(request.url());
      }
    });

    await table.getByRole("button", { name: "Load more" }).click();
    await expect(rowNames).toHaveCount(10);

    await table.locator("input[name=name]").fill("alpha");
    await expect.poll(() => refreshUrls.length).toBeGreaterThanOrEqual(2);
    const lastRefreshUrl = new URL(refreshUrls[refreshUrls.length - 1]);
    expect(lastRefreshUrl.searchParams.get("cursor")).toBeNull();
    await expect(rowNames).toHaveCount(5);
    await expect(rowNames.first()).toHaveText("alpha");
  });
});
