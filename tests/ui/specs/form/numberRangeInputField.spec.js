import { openExamplePanel } from "../../examplePanel.js";
import { expect, test } from "../../fixture.js";
import { expectTickLabelContained } from "../../tickLabelGeometry.js";

const numberRangeSection = "#number-range-input-field-demo";
const cpuQuotaBox = `${numberRangeSection} input[name=cpuQuota]`;
const cpuQuotaState = `${numberRangeSection} p:has-text("cpuQuota:")`;

async function typeAndDispatchChange(numberBox, typedValue) {
  await numberBox.fill(typedValue);
  await numberBox.dispatchEvent("change");
}

test.describe("NumberRangeInputField", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto(`/index.html${numberRangeSection}`);
    await expect(page.locator(cpuQuotaState)).toHaveText("cpuQuota: 100");
  });

  test("@smoke a typed value commits clamped and snapped to the step", async ({
    page,
  }) => {
    await typeAndDispatchChange(page.locator(cpuQuotaBox), "137");

    await expect(page.locator(cpuQuotaState)).toHaveText("cpuQuota: 140");
    await expect(page.locator(cpuQuotaBox)).toHaveValue("140");
  });

  test("@browser leaving the box commits the typed value", async ({ page }) => {
    await page.locator(cpuQuotaBox).fill("250");
    await page.locator(cpuQuotaBox).blur();

    await expect(page.locator(cpuQuotaState)).toHaveText("cpuQuota: 250");
  });

  test("a partial value does not reach the state before the commit", async ({
    page,
  }) => {
    await page.locator(cpuQuotaBox).fill("5");

    await expect(page.locator(cpuQuotaState)).toHaveText("cpuQuota: 100");
  });

  test("a value above the maximum commits as the maximum", async ({ page }) => {
    await typeAndDispatchChange(page.locator(cpuQuotaBox), "9999");

    await expect(page.locator(cpuQuotaState)).toHaveText("cpuQuota: 400");
  });

  test("an empty box reverts to the bound value", async ({ page }) => {
    await typeAndDispatchChange(page.locator(cpuQuotaBox), "");

    await expect(page.locator(cpuQuotaBox)).toHaveValue("100");
    await expect(page.locator(cpuQuotaState)).toHaveText("cpuQuota: 100");
  });

  test("@browser the slider writes the state and the box follows", async ({
    page,
  }) => {
    const quotaSlider = page
      .locator(`${numberRangeSection} input[type=range]`)
      .first();
    await quotaSlider.focus();
    await quotaSlider.press("ArrowRight");

    await expect(page.locator(cpuQuotaState)).toHaveText("cpuQuota: 110");
    await expect(page.locator(cpuQuotaBox)).toHaveValue("110");
  });
});

test.describe("NumberRangeInputField clearable", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto(`/index.html${numberRangeSection}`);
  });

  test("@browser clearing the box writes an empty string and keeps the slider at minimum", async ({
    page,
  }) => {
    const panel = await openExamplePanel(
      page,
      numberRangeSection,
      "Clearable Optional Value",
    );
    const input = panel.locator('input[name="optionalMax"]');
    const slider = panel.locator("input[type=range]");
    const readout = panel.locator("p", { hasText: "optionalMax:" });
    const form = panel.locator("form");

    await expect(input).toHaveValue("100");
    await expect(slider).toHaveValue("100");
    await expect(readout).toContainText("optionalMax: 100");

    await input.fill("");
    await input.dispatchEvent("change");

    await expect(input).toHaveValue("");
    await expect(readout).toContainText('optionalMax: ""');
    await expect(slider).toHaveValue("10");
    expect(
      await form.evaluate((element) =>
        new FormData(element).get("optionalMax"),
      ),
    ).toBe("");
  });

  test("@browser non-empty values keep clamping and snapping after a clear", async ({
    page,
  }) => {
    const panel = await openExamplePanel(
      page,
      numberRangeSection,
      "Clearable Optional Value",
    );
    const input = panel.locator('input[name="optionalMax"]');
    const slider = panel.locator("input[type=range]");
    const readout = panel.locator("p", { hasText: "optionalMax:" });

    await input.fill("");
    await input.dispatchEvent("change");
    await expect(readout).toContainText('optionalMax: ""');

    await input.fill("9999");
    await input.dispatchEvent("change");
    await expect(input).toHaveValue("400");
    await expect(slider).toHaveValue("400");
    await expect(readout).toContainText("optionalMax: 400");

    await input.fill("137");
    await input.dispatchEvent("change");
    await expect(input).toHaveValue("140");
    await expect(slider).toHaveValue("140");
    await expect(readout).toContainText("optionalMax: 140");
  });
});

test.describe("NumberRangeInputField separate bounds", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto(`/index.html${numberRangeSection}`);
  });

  test("@smoke separate input and slider bounds keep the input value above the slider max", async ({
    page,
  }) => {
    const panel = await openExamplePanel(
      page,
      numberRangeSection,
      "Separate Bounds & Live Sync",
    );
    const input = panel.locator('input[name="cpuQuotaSeparate"]');
    const slider = panel.locator("input[type=range]");
    const readout = panel.locator("p", { hasText: "cpuQuota:" });

    await expect(readout).toContainText("cpuQuota: 64");
    await expect(readout).toContainText("cpuQuotaSlider: 64");

    await input.fill("256");
    await input.dispatchEvent("change");

    await expect(readout).toContainText("cpuQuota: 256");
    await expect(readout).toContainText("cpuQuotaSlider: 128");
    await expect(slider).toHaveValue("128");
    await expect(input).toHaveValue("256");
  });

  test("@browser live sync follows typed input before the change commit", async ({
    page,
  }) => {
    const panel = await openExamplePanel(
      page,
      numberRangeSection,
      "Separate Bounds & Live Sync",
    );
    const input = panel.locator('input[name="cpuQuotaSeparate"]');
    const slider = panel.locator("input[type=range]");
    const readout = panel.locator("p", { hasText: "cpuQuota:" });

    await input.fill("64");
    await input.dispatchEvent("change");
    await expect(readout).toContainText("cpuQuota: 64");
    await expect(slider).toHaveValue("64");

    await input.fill("20");
    await expect(slider).toHaveValue("20");
    await expect(readout).toContainText("cpuQuota: 64");

    await input.dispatchEvent("change");
    await expect(readout).toContainText("cpuQuota: 20");
  });

  test("@smoke tick labels render their text below the track", async ({
    page,
  }) => {
    const panel = await openExamplePanel(
      page,
      numberRangeSection,
      "Separate Bounds & Live Sync",
    );
    const labels = panel.locator("[data-ui-range-slider-track-tick-label]");
    await expect(labels).toHaveCount(3);
    await expect(labels.nth(0)).toHaveText("small apps");
    await expect(labels.nth(1)).toHaveText("big apps");
    await expect(labels.nth(2)).toHaveText("heavy apps");
  });

  test("@browser tick marks include the final track endpoint", async ({
    page,
  }) => {
    const panel = await openExamplePanel(
      page,
      numberRangeSection,
      "Separate Bounds & Live Sync",
    );
    const tickMarks = panel.locator("[data-ui-range-slider-track-tick-mark]");
    await expect(tickMarks).toHaveCount(14);
    const trackBox = await panel
      .locator("input[type=range]")
      .locator("xpath=..")
      .boundingBox();
    const finalTickBox = await tickMarks.last().boundingBox();
    const finalTickCenter = finalTickBox.x + finalTickBox.width / 2;
    expect(
      Math.abs(finalTickCenter - (trackBox.x + trackBox.width)),
    ).toBeLessThanOrEqual(2);
  });

  test("@browser tick labels stay inside the track and clear the number field", async ({
    page,
  }) => {
    const panel = await openExamplePanel(
      page,
      numberRangeSection,
      "Separate Bounds & Live Sync",
    );
    const fieldsetBox = await panel
      .locator('input[name="cpuQuotaSeparate"]')
      .locator("xpath=ancestor::fieldset[1]")
      .boundingBox();
    const trackBox = await panel
      .locator("input[type=range]")
      .locator("xpath=..")
      .boundingBox();
    const labels = panel.locator("[data-ui-range-slider-track-tick-label]");
    const firstLabelBox = await labels.nth(0).boundingBox();

    expect(firstLabelBox.x).toBeGreaterThan(fieldsetBox.x + fieldsetBox.width);
    expect(firstLabelBox.x).toBeGreaterThanOrEqual(trackBox.x - 0.5);
    expect(firstLabelBox.x).toBeLessThanOrEqual(trackBox.x + 1);
    for (const label of await labels.all()) {
      const labelBox = await label.boundingBox();
      expect(labelBox.x).toBeGreaterThanOrEqual(trackBox.x - 0.5);
      expect(labelBox.x + labelBox.width).toBeLessThanOrEqual(
        trackBox.x + trackBox.width + 0.5,
      );
    }
  });

  test("@browser the slider track center aligns with the number fieldset center", async ({
    page,
  }) => {
    const panel = await openExamplePanel(
      page,
      numberRangeSection,
      "Separate Bounds & Live Sync",
    );
    const fieldsetBox = await panel
      .locator('input[name="cpuQuotaSeparate"]')
      .locator("xpath=ancestor::fieldset[1]")
      .boundingBox();
    const trackBox = await panel
      .locator("input[type=range]")
      .locator("xpath=..")
      .boundingBox();
    const fieldsetCenterY = fieldsetBox.y + fieldsetBox.height / 2;
    const trackCenterY = trackBox.y + trackBox.height / 2;

    expect(Math.abs(fieldsetCenterY - trackCenterY)).toBeLessThanOrEqual(1);
  });

  test("@browser rotated tick labels clear the field and keep the track aligned", async ({
    page,
  }) => {
    const panel = await openExamplePanel(
      page,
      numberRangeSection,
      "Tick Label Orientations",
    );
    const orientationCases = [
      { name: "cpuQuotaOrientationHorizontal", angle: 0 },
      { name: "cpuQuotaOrientationDiagonal", angle: -45 },
      { name: "cpuQuotaOrientationVertical", angle: -90 },
      { name: "cpuQuotaOrientationCustom", angle: 30 },
    ];
    for (const orientationCase of orientationCases) {
      const input = panel.locator(`input[name="${orientationCase.name}"]`);
      const container = input.locator(
        "xpath=ancestor::div[@data-ui-number-range-root][1]",
      );
      const fieldsetBox = await input
        .locator("xpath=ancestor::fieldset[1]")
        .boundingBox();
      const trackBox = await container
        .locator("input[type=range]")
        .locator("xpath=..")
        .boundingBox();
      const rowBox = await container
        .locator("[data-ui-number-range-row]")
        .boundingBox();
      const fieldsetCenterY = fieldsetBox.y + fieldsetBox.height / 2;
      const trackCenterY = trackBox.y + trackBox.height / 2;
      expect(Math.abs(fieldsetCenterY - trackCenterY)).toBeLessThanOrEqual(1);

      const labels = container.locator(
        "[data-ui-range-slider-track-tick-label]",
      );
      await expect(labels).toHaveCount(3);
      for (const label of await labels.all()) {
        await expectTickLabelContained(label, {
          fieldsetBox,
          trackBox,
          containerBox: rowBox,
          expectedAngle: orientationCase.angle,
        });
      }
    }
  });

  test("@browser rotated tick labels stay contained when slider min-height leaves slack", async ({
    page,
  }) => {
    const panel = await openExamplePanel(
      page,
      numberRangeSection,
      "Tick Label Orientations",
    );
    const input = panel.locator('input[name="cpuQuotaOrientationVertical"]');
    const container = input.locator(
      "xpath=ancestor::div[@data-ui-number-range-root][1]",
    );
    const sliderRoot = container.locator("[data-ui-range-slider-root]");
    await sliderRoot.evaluate((element) => {
      element.style.minHeight = "12rem";
    });
    await container.evaluate((element) => {
      element.style.width = "90%";
    });
    const row = container.locator("[data-ui-number-range-row]");
    const labels = container.locator("[data-ui-range-slider-track-tick-label]");
    await expect
      .poll(async () => {
        const lastLabelBox = await labels.last().boundingBox();
        const rowBox = await row.boundingBox();
        return (
          lastLabelBox.y + lastLabelBox.height <= rowBox.y + rowBox.height + 1
        );
      })
      .toBe(true);
    await expect
      .poll(async () => {
        const currentTrackBox = await container
          .locator("input[type=range]")
          .locator("xpath=..")
          .boundingBox();
        const currentFieldsetBox = await input
          .locator("xpath=ancestor::fieldset[1]")
          .boundingBox();
        const trackCenterY = currentTrackBox.y + currentTrackBox.height / 2;
        const fieldsetCenterY =
          currentFieldsetBox.y + currentFieldsetBox.height / 2;
        return Math.abs(fieldsetCenterY - trackCenterY);
      })
      .toBeLessThanOrEqual(1);
    const fieldsetBox = await input
      .locator("xpath=ancestor::fieldset[1]")
      .boundingBox();
    const trackBox = await container
      .locator("input[type=range]")
      .locator("xpath=..")
      .boundingBox();
    const rowBox = await row.boundingBox();
    for (const label of await labels.all()) {
      await expectTickLabelContained(label, {
        fieldsetBox,
        trackBox,
        containerBox: rowBox,
        expectedAngle: -90,
      });
    }
  });
});

test.describe("NumberRangeInputField HTMX navigation", () => {
  test("@browser @smoke state registers after an HTMX swap into an x-if template", async ({
    page,
  }) => {
    await page.goto(`/index.html${numberRangeSection}`, {
      waitUntil: "domcontentloaded",
    });
    await page.waitForFunction(() => window.Alpine !== undefined);
    const componentHtml = await page
      .locator(`${numberRangeSection} [data-ui-number-range-root]`)
      .first()
      .evaluate((element) => element.outerHTML);
    const indexResponse = await page.request.get("/index.html");
    const indexHtml = await indexResponse.text();
    const headHtml = indexHtml.match(/<head>[\s\S]*?<\/head>/i)?.[0];
    expect(headHtml).toBeTruthy();

    const pageErrors = [];
    page.on("pageerror", (error) => pageErrors.push(error.message));
    page.on("console", (message) => {
      if (message.type() === "error") {
        pageErrors.push(message.text());
      }
    });
    await page.route("**/issue78-page.html", (route) =>
      route.fulfill({
        contentType: "text/html",
        body: `<!DOCTYPE html><html>${headHtml}<body><button id="load-fragment" hx-get="/issue78-fragment" hx-target="#page-content" hx-swap="beforeend">Load</button><div id="page-content"><template id="pre-existing-target-template"><script data-ui-template-script>window.__preExistingTargetTemplateScriptRan = true</script></template></div><div id="oob-target"></div><div id="oob-component-target"></div><template id="pre-existing-template"><script data-ui-template-script>window.__preExistingMarkedTemplateScriptRan = true</script></template></body></html>`,
      }),
    );
    await page.route("**/issue78-fragment", (route) =>
      route.fulfill({
        contentType: "text/html",
        body: `<div x-data="{ isOpen: false, cpuQuota: 100 }"><button id="open-modal" @click="isOpen = true">Open</button><p id="swapped-state">cpuQuota: <span x-text="cpuQuota"></span></p><template x-if="isOpen"><div id="swapped-modal">${componentHtml}</div></template><template id="unmarked-template"><script>window.__unmarkedTemplateScriptRan = true</script></template><template id="module-template"><script type="module" data-ui-template-script>window.__moduleTemplateScriptRan = true</script></template></div><div id="oob-target" hx-swap-oob="innerHTML"><template><script data-ui-template-script>window.__oobTemplateScriptRan = document.querySelector("#oob-target template") !== null</script></template></div><div id="oob-adjacent" hx-swap-oob="afterend:#oob-target"><template><script data-ui-template-script>window.__oobAdjacentTemplateScriptRan = document.getElementById("oob-target")?.nextElementSibling?.tagName === "TEMPLATE"</script></template></div><div id="oob-component-target" hx-swap-oob="innerHTML"><template><script data-ui-template-script>window.Alpine.data("issue78FreshOob", () => ({ value: "registered" }))</script></template><span id="oob-component-state" x-data="issue78FreshOob" x-text="value"></span></div>`,
      }),
    );

    await page.goto("/issue78-page.html", { waitUntil: "domcontentloaded" });
    await page.waitForFunction(
      () => window.Alpine !== undefined && window.htmx !== undefined,
    );
    const initialHeadTemplateScriptCount = await page.evaluate(
      () =>
        document.head.querySelectorAll("script[data-ui-template-script]")
          .length,
    );
    await page.locator("#load-fragment").click();
    await page.locator("#open-modal").click();
    const modalInput = page.locator('#swapped-modal input[name="cpuQuota"]');
    await expect(modalInput).toBeVisible();
    await expect(modalInput).toHaveValue("100");
    expect(
      await page.evaluate(() => window.__unmarkedTemplateScriptRan),
    ).toBeUndefined();
    expect(
      await page.evaluate(() => window.__preExistingMarkedTemplateScriptRan),
    ).toBeUndefined();
    expect(
      await page.evaluate(() => window.__preExistingTargetTemplateScriptRan),
    ).toBeUndefined();
    await expect(page.locator("#oob-component-state")).toHaveText("registered");
    await expect
      .poll(() => page.evaluate(() => window.__oobTemplateScriptRan))
      .toBe(true);
    await expect
      .poll(() => page.evaluate(() => window.__oobAdjacentTemplateScriptRan))
      .toBe(true);
    await expect
      .poll(() => page.evaluate(() => window.__moduleTemplateScriptRan))
      .toBe(true);
    await expect
      .poll(() =>
        page.evaluate(
          () =>
            document.head.querySelectorAll("script[data-ui-template-script]")
              .length,
        ),
      )
      .toBe(initialHeadTemplateScriptCount);

    await typeAndDispatchChange(modalInput, "137");
    await expect(page.locator("#swapped-state")).toHaveText("cpuQuota: 140");
    expect(pageErrors).toEqual([]);
  });
});
