import { expect, test } from "../../fixture.js";

const autofillTargets = [
  {
    name: "InputField",
    selector: "#input-field-demo input[name=name]",
  },
  {
    name: "TextArea",
    selector: "#text-area-demo textarea",
  },
  {
    name: "DateTimePicker",
    selector: "#date-time-picker-demo input[type=text]",
  },
  {
    name: "DualSelectInput",
    selector: "#dual-select-input-demo input[type=text]",
  },
  {
    name: "SearchableSelectInput",
    selector: "#searchable-select-input-demo input[role=combobox]",
  },
];

function parseRgbColor(colorValue) {
  const match = colorValue.match(
    /^rgba?\(\s*(\d{1,3})\s*,\s*(\d{1,3})\s*,\s*(\d{1,3})\s*(?:,\s*([\d.]+)\s*)?\)$/,
  );
  expect(match, `UnparseableColor: ${colorValue}`).not.toBeNull();
  return {
    red: Number(match[1]),
    green: Number(match[2]),
    blue: Number(match[3]),
    alpha: match[4] === undefined ? 1 : Number(match[4]),
  };
}

test.describe("Chrome autofill", () => {
  test.beforeEach(async ({ page, browserName }) => {
    test.skip(
      browserName !== "chromium" ||
        Boolean(process.env.UI_TEST_LIGHTPANDA_CDP_URL),
      "requires Chromium CDP autofill forcing",
    );
    await page.goto("/index.html", { waitUntil: "domcontentloaded" });
    await page.waitForFunction(() => window.Alpine !== undefined);
  });

  async function createAutofillForcingSession(page) {
    const client = await page.context().newCDPSession(page);
    await client.send("DOM.enable");
    await client.send("CSS.enable");
    const { root } = await client.send("DOM.getDocument");
    return {
      async forceAutofill(selector) {
        const { nodeId } = await client.send("DOM.querySelector", {
          nodeId: root.nodeId,
          selector,
        });
        await client.send("CSS.forcePseudoState", {
          nodeId,
          forcedPseudoClasses: ["autofill"],
        });
      },
    };
  }

  test("@browser autofill keeps the dark field surface and light text", async ({
    page,
  }) => {
    const autofillForcingSession = await createAutofillForcingSession(page);

    for (const target of autofillTargets) {
      await test.step(target.name, async () => {
        const input = page.locator(target.selector).first();
        await input.waitFor({ state: "attached" });
        await autofillForcingSession.forceAutofill(target.selector);
        await input.evaluate(async (element) => {
          await Promise.allSettled(
            element.getAnimations().map((animation) => animation.finished),
          );
        });

        const styles = await input.evaluate((element) => {
          const computed = getComputedStyle(element);
          return {
            backgroundColor: computed.backgroundColor,
            caretColor: computed.caretColor,
            textFillColor: computed.webkitTextFillColor,
          };
        });

        const background = parseRgbColor(styles.backgroundColor);
        expect(
          background.alpha,
          `${target.name} background: ${styles.backgroundColor}`,
        ).toBeGreaterThan(0.05);
        expect(
          Math.max(background.red, background.green, background.blue),
          `${target.name} background: ${styles.backgroundColor}`,
        ).toBeLessThan(150);

        const textFill = parseRgbColor(styles.textFillColor);
        expect(
          Math.min(textFill.red, textFill.green, textFill.blue),
          `${target.name} text fill: ${styles.textFillColor}`,
        ).toBeGreaterThan(200);

        const caret = parseRgbColor(styles.caretColor);
        expect(
          Math.min(caret.red, caret.green, caret.blue),
          `${target.name} caret: ${styles.caretColor}`,
        ).toBeGreaterThan(200);
      });
    }
  });

  test("@browser autofill syncs the InputField state and floating legend", async ({
    page,
  }) => {
    const inputSelector = "#input-field-demo input[name=name]";
    const input = page.locator(inputSelector).first();
    await input.waitFor({ state: "attached" });
    await input.evaluate((element) => {
      element.value = "autofilled@example.com";
    });

    const autofillForcingSession = await createAutofillForcingSession(page);
    await autofillForcingSession.forceAutofill(inputSelector);

    const section = page.locator("#input-field-demo");
    await expect(
      section.locator("p", { hasText: "Value:" }).first().locator("span"),
    ).toHaveText("autofilled@example.com");
    await expect(
      section.locator('fieldset:has(input[name="name"]) legend').first(),
    ).toBeVisible();
  });
});
