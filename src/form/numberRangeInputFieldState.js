UiToolset.RegisterAlpineState(() => {
  function decimalPlacesCounter(numberText) {
    const [mantissaText, exponentText = "0"] = String(numberText)
      .toLowerCase()
      .split("e");
    const decimalSeparatorIndex = mantissaText.indexOf(".");
    let mantissaDecimalPlaces = 0;
    if (decimalSeparatorIndex !== -1) {
      mantissaDecimalPlaces = mantissaText.length - decimalSeparatorIndex - 1;
    }
    return Math.max(mantissaDecimalPlaces - Number(exponentText), 0);
  }

  Alpine.data(
    "numberRangeInputField",
    (
      inputMinText,
      inputMaxText,
      inputStepText,
      sliderMinText,
      sliderMaxText,
      sliderStepText,
      inputStatePath,
      sliderStatePath,
      shouldSyncSliderOnInput,
    ) => ({
      numberRangeTypedValue: "",
      numberRangeSliderValue: 0,
      lastSyncedSliderValue: null,
      shouldSyncSliderOnInput: Boolean(shouldSyncSliderOnInput),

      boundedNumberRangeValueResolver(
        typedValue,
        fallbackValue,
        minValueText,
        maxValueText,
        stepText,
      ) {
        const minValue = Number(minValueText);
        const maxValue = Number(maxValueText);
        const stepSize = Number(stepText);

        let candidateValue = Number.parseFloat(typedValue);
        if (Number.isNaN(candidateValue)) {
          candidateValue = Number.parseFloat(fallbackValue);
        }
        if (Number.isNaN(candidateValue)) {
          candidateValue = minValue;
        }

        const clampedValue = Math.min(
          Math.max(candidateValue, minValue),
          maxValue,
        );
        if (!(stepSize > 0)) {
          return clampedValue;
        }
        const floatingPointTolerance = 1e-9;
        const lastStepCountBelowMax = Math.floor(
          (maxValue - minValue) / stepSize + floatingPointTolerance,
        );
        const nearestStepCount = Math.round(
          (clampedValue - minValue) / stepSize,
        );
        const stepCountFromMin = Math.min(
          nearestStepCount,
          lastStepCountBelowMax,
        );
        const steppedValue = minValue + stepCountFromMin * stepSize;
        const valuePrecision = Math.max(
          decimalPlacesCounter(minValueText),
          decimalPlacesCounter(stepText),
        );
        return Number(steppedValue.toFixed(valuePrecision));
      },

      writeStatePath(statePath, value) {
        if (statePath === "") {
          return;
        }
        Alpine.evaluate(this.$el, `${statePath} = ${JSON.stringify(value)}`);
      },

      applySliderValueFromInput(sliderValue) {
        this.lastSyncedSliderValue = sliderValue;
        this.numberRangeSliderValue = sliderValue;
        if (sliderStatePath !== inputStatePath) {
          this.writeStatePath(sliderStatePath, sliderValue);
        }
      },

      syncNumberRangeInputFromPath(boundValue) {
        const typedValueText = String(boundValue ?? "");
        this.numberRangeTypedValue = typedValueText;
        const sliderValue = this.boundedNumberRangeValueResolver(
          typedValueText,
          boundValue,
          sliderMinText,
          sliderMaxText,
          sliderStepText,
        );
        this.applySliderValueFromInput(sliderValue);
      },

      syncNumberRangeSliderFromTypedValue() {
        if (!this.shouldSyncSliderOnInput) {
          return;
        }
        const sliderValue = this.boundedNumberRangeValueResolver(
          this.numberRangeTypedValue,
          this.numberRangeSliderValue,
          sliderMinText,
          sliderMaxText,
          sliderStepText,
        );
        this.applySliderValueFromInput(sliderValue);
      },

      commitNumberRangeTypedValue(fallbackValue) {
        const boundedInputValue = this.boundedNumberRangeValueResolver(
          this.numberRangeTypedValue,
          fallbackValue,
          inputMinText,
          inputMaxText,
          inputStepText,
        );
        this.numberRangeTypedValue = String(boundedInputValue);
        const sliderValue = this.boundedNumberRangeValueResolver(
          String(boundedInputValue),
          boundedInputValue,
          sliderMinText,
          sliderMaxText,
          sliderStepText,
        );
        this.applySliderValueFromInput(sliderValue);
        return boundedInputValue;
      },

      syncStatePathsFromSliderValue(newValue) {
        const numericValue = Number(newValue);
        if (numericValue === this.lastSyncedSliderValue) {
          return;
        }
        this.lastSyncedSliderValue = numericValue;
        const resolvedInputValue = this.boundedNumberRangeValueResolver(
          String(numericValue),
          numericValue,
          inputMinText,
          inputMaxText,
          inputStepText,
        );
        this.writeStatePath(inputStatePath, resolvedInputValue);
        if (sliderStatePath !== inputStatePath) {
          this.writeStatePath(sliderStatePath, numericValue);
        }
      },

      syncNumberRangeSliderFromPath(boundValue) {
        if (sliderStatePath === inputStatePath) {
          return;
        }
        const numericBoundValue = Number(boundValue);
        const boundedSliderValue = this.boundedNumberRangeValueResolver(
          String(boundValue ?? ""),
          boundValue,
          sliderMinText,
          sliderMaxText,
          sliderStepText,
        );
        if (boundedSliderValue === Number(this.numberRangeSliderValue)) {
          if (numericBoundValue !== boundedSliderValue) {
            this.writeStatePath(sliderStatePath, boundedSliderValue);
          }
          return;
        }
        this.lastSyncedSliderValue = boundedSliderValue;
        this.numberRangeSliderValue = boundedSliderValue;
        const resolvedInputValue = this.boundedNumberRangeValueResolver(
          String(boundedSliderValue),
          boundedSliderValue,
          inputMinText,
          inputMaxText,
          inputStepText,
        );
        this.writeStatePath(inputStatePath, resolvedInputValue);
        if (numericBoundValue !== boundedSliderValue) {
          this.writeStatePath(sliderStatePath, boundedSliderValue);
        }
      },

      init() {
        this.$watch("numberRangeSliderValue", (newValue) =>
          this.syncStatePathsFromSliderValue(newValue),
        );
        if (sliderStatePath !== inputStatePath) {
          this.$watch(sliderStatePath, (boundValue) =>
            this.syncNumberRangeSliderFromPath(boundValue),
          );
        }
      },
    }),
  );
});
