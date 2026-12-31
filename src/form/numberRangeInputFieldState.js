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
      isClearable,
    ) => ({
      numberRangeTypedValue: "",
      numberRangeSliderValue: 0,
      lastSyncedSliderValue: null,
      shouldSyncSliderOnInput: Boolean(shouldSyncSliderOnInput),
      isClearable: Boolean(isClearable),
      numberRangeTickLabelsHeightChangeListener: null,

      numberRangeTypedValueIsEmptyResolver() {
        return String(this.numberRangeTypedValue ?? "").trim() === "";
      },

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
        let fallbackValue = this.numberRangeSliderValue;
        if (this.isClearable && this.numberRangeTypedValueIsEmptyResolver()) {
          fallbackValue = sliderMinText;
        }
        const sliderValue = this.boundedNumberRangeValueResolver(
          this.numberRangeTypedValue,
          fallbackValue,
          sliderMinText,
          sliderMaxText,
          sliderStepText,
        );
        this.applySliderValueFromInput(sliderValue);
      },

      commitNumberRangeTypedValue(fallbackValue) {
        if (this.isClearable && this.numberRangeTypedValueIsEmptyResolver()) {
          this.numberRangeTypedValue = "";
          const sliderMinValue = this.boundedNumberRangeValueResolver(
            sliderMinText,
            sliderMinText,
            sliderMinText,
            sliderMaxText,
            sliderStepText,
          );
          this.applySliderValueFromInput(sliderMinValue);
          return "";
        }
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

      applyNumberRangeWrapperTranslate(wrapperElement, extraHeightPx) {
        const baseTranslateRem = Number(
          wrapperElement.dataset.uiNumberRangeSliderTranslateRem ?? 0,
        );
        if (extraHeightPx <= 0) {
          if (baseTranslateRem === 0) {
            wrapperElement.style.removeProperty("transform");
            return;
          }
          wrapperElement.style.transform = `translateY(${baseTranslateRem}rem)`;
          return;
        }
        wrapperElement.style.transform = `translateY(calc(${baseTranslateRem}rem + ${extraHeightPx / 2}px))`;
      },

      applyNumberRangeRowPadding(rowElement, extraHeightPx, rootGrowthPx) {
        const basePaddingRem = Number(
          rowElement.dataset.uiNumberRangeRowPaddingRem ?? 0,
        );
        const paddingSource =
          rowElement.dataset.uiNumberRangeRowPaddingSource ?? "none";
        if (extraHeightPx <= 0) {
          if (paddingSource !== "inline" || basePaddingRem <= 0) {
            rowElement.style.removeProperty("padding-bottom");
            return;
          }
          rowElement.style.paddingBottom = `${basePaddingRem}rem`;
          return;
        }
        const rowExtraPaddingPx = Math.max(0, extraHeightPx - rootGrowthPx / 2);
        rowElement.style.paddingBottom = `calc(${basePaddingRem}rem + ${rowExtraPaddingPx}px)`;
      },

      applyNumberRangeTickLabelsHeight(extraHeightPx, rootGrowthPx) {
        const wrapperElement = this.$el.querySelector(
          "[data-ui-number-range-slider-wrapper]",
        );
        if (wrapperElement) {
          this.applyNumberRangeWrapperTranslate(wrapperElement, extraHeightPx);
        }
        const rowElement = this.$el.querySelector("[data-ui-number-range-row]");
        if (rowElement) {
          this.applyNumberRangeRowPadding(
            rowElement,
            extraHeightPx,
            rootGrowthPx,
          );
        }
      },

      syncNumberRangeTickLabelsHeightFromDom() {
        const sliderRoot = this.$el.querySelector(
          "[data-ui-range-slider-root]",
        );
        if (!sliderRoot) {
          return;
        }
        const extraHeightPx = Number(
          sliderRoot.dataset.uiRangeSliderTickLabelExtraHeightPx ?? 0,
        );
        const rootGrowthPx = Number(
          sliderRoot.dataset.uiRangeSliderTickLabelRootGrowthPx ?? 0,
        );
        this.applyNumberRangeTickLabelsHeight(extraHeightPx, rootGrowthPx);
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
        this.numberRangeTickLabelsHeightChangeListener = (event) => {
          const extraHeightPx = Number(event.detail?.extraHeightPx ?? 0);
          const rootGrowthPx = Number(event.detail?.rootGrowthPx ?? 0);
          this.applyNumberRangeTickLabelsHeight(extraHeightPx, rootGrowthPx);
        };
        this.$el.addEventListener(
          "ui-range-slider-tick-labels-height-change",
          this.numberRangeTickLabelsHeightChangeListener,
        );
        this.syncNumberRangeTickLabelsHeightFromDom();
      },

      destroy() {
        if (this.numberRangeTickLabelsHeightChangeListener) {
          this.$el.removeEventListener(
            "ui-range-slider-tick-labels-height-change",
            this.numberRangeTickLabelsHeightChangeListener,
          );
        }
        this.numberRangeTickLabelsHeightChangeListener = null;
      },
    }),
  );
});
