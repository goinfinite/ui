import { expect } from "./fixture.js";

async function labelRotationDegreesOf(label) {
  return label.evaluate((element) => {
    const transformValue = getComputedStyle(element).transform;
    if (transformValue === "none") {
      return 0;
    }
    const matrixValues = transformValue
      .match(/matrix\(([^)]+)\)/)?.[1]
      .split(",")
      .map(Number);
    return (Math.atan2(matrixValues[1], matrixValues[0]) * 180) / Math.PI;
  });
}

export async function expectTickLabelContained(label, options) {
  const labelBox = await label.boundingBox();
  if (options.fieldsetBox) {
    expect(labelBox.x).toBeGreaterThan(
      options.fieldsetBox.x + options.fieldsetBox.width,
    );
  }
  expect(labelBox.x).toBeGreaterThanOrEqual(options.trackBox.x - 1);
  expect(labelBox.x + labelBox.width).toBeLessThanOrEqual(
    options.trackBox.x + options.trackBox.width + 1,
  );
  expect(labelBox.y).toBeGreaterThanOrEqual(
    options.trackBox.y + options.trackBox.height - 1,
  );
  expect(labelBox.y + labelBox.height).toBeLessThanOrEqual(
    options.containerBox.y + options.containerBox.height + 1,
  );
  const computedRotationDegrees = await labelRotationDegreesOf(label);
  expect(
    Math.abs(computedRotationDegrees - options.expectedAngle),
  ).toBeLessThanOrEqual(0.5);
}
