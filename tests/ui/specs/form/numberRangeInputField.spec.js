import { openExamplePanel } from "../../examplePanel.js";
import { expect, test } from "../../fixture.js";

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
});
