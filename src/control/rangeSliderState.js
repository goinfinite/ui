UiToolset.RegisterAlpineState(() => {
  Alpine.data("rangeSliderTrackTicks", () => ({
    get trackTickPercents() {
      const sliderRoot = this.$el.closest("[data-ui-range-slider-root]");
      if (!sliderRoot) {
        return [];
      }
      const sliderData = Alpine.$data(sliderRoot);
      const step = Number(sliderData.trackTickStep);
      const start = Number(sliderData.trackStartValue);
      const end = Number(sliderData.trackEndValue);
      if (!(step > 0) || !(end > start)) {
        return [];
      }
      const tickCount = Math.floor((end - start) / step);
      if (tickCount > 200) {
        return [];
      }
      const percents = [];
      for (let index = 0; index <= tickCount; index++) {
        const percent = ((index * step) / (end - start)) * 100;
        percents.push(Math.min(Math.max(percent, 0), 100));
      }
      const lastPercent = percents[percents.length - 1];
      if (lastPercent === undefined || 100 - lastPercent > 1e-9) {
        percents.push(100);
      }
      return percents;
    },
  }));

  Alpine.data("rangeSliderTickLabels", () => ({
    trackTickLabelsLayout: {
      width: 0,
      heightPx: 0,
      extraHeightPx: 0,
      labelSizesKey: "",
    },
    trackTickLabelsResizeObserver: null,
    trackTickLabelsAngleDegrees: 0,

    get trackTickLabelsLayerStyle() {
      const layerHeightPx = this.trackTickLabelsLayout.heightPx;
      if (layerHeightPx <= 0) {
        return "";
      }
      return `height: ${layerHeightPx}px`;
    },

    resolveTrackTickLabelRotatedSize(labelWidth, labelHeight) {
      const angleRadians = (this.trackTickLabelsAngleDegrees * Math.PI) / 180;
      const absoluteCosine = Math.abs(Math.cos(angleRadians));
      const absoluteSine = Math.abs(Math.sin(angleRadians));
      return {
        width: labelWidth * absoluteCosine + labelHeight * absoluteSine,
        height: labelWidth * absoluteSine + labelHeight * absoluteCosine,
      };
    },

    applyTrackTickLabelsRootPadding(rootElement, extraHeightPx) {
      if (extraHeightPx <= 0) {
        rootElement.style.removeProperty("padding-bottom");
        return;
      }
      const basePaddingRem = Number(
        rootElement.dataset.uiRangeSliderRootPaddingRem ?? 0,
      );
      rootElement.style.paddingBottom = `calc(${basePaddingRem}rem + ${extraHeightPx}px)`;
    },

    applyTrackTickLabelsExtraHeight(extraHeightPx) {
      const rootElement = this.$el.closest("[data-ui-range-slider-root]");
      if (!rootElement) {
        return;
      }
      rootElement.style.removeProperty("padding-bottom");
      const rootBaseHeightPx = rootElement.getBoundingClientRect().height;
      this.applyTrackTickLabelsRootPadding(rootElement, extraHeightPx);
      const rootHeightAfterPaddingPx =
        rootElement.getBoundingClientRect().height;
      const rootGrowthPx = Math.max(
        0,
        rootHeightAfterPaddingPx - rootBaseHeightPx,
      );
      rootElement.dataset.uiRangeSliderTickLabelExtraHeightPx =
        String(extraHeightPx);
      rootElement.dataset.uiRangeSliderTickLabelRootGrowthPx =
        String(rootGrowthPx);
      rootElement.dispatchEvent(
        new CustomEvent("ui-range-slider-tick-labels-height-change", {
          bubbles: true,
          detail: { extraHeightPx, rootGrowthPx },
        }),
      );
    },

    refreshTrackTickLabelsLayout() {
      const labelsLayerWidth = this.$el.getBoundingClientRect().width;
      const labelElements = this.$el.querySelectorAll(
        "[data-ui-range-slider-track-tick-label]",
      );
      let baseLabelHeightPx = 0;
      let maximumLabelHeightPx = 0;
      const labelSizeTexts = [];
      for (const labelElement of labelElements) {
        baseLabelHeightPx = Math.max(
          baseLabelHeightPx,
          labelElement.offsetHeight,
        );
        labelSizeTexts.push(
          `${labelElement.offsetWidth}x${labelElement.offsetHeight}`,
        );
        const rotatedSize = this.resolveTrackTickLabelRotatedSize(
          labelElement.offsetWidth,
          labelElement.offsetHeight,
        );
        maximumLabelHeightPx = Math.max(
          maximumLabelHeightPx,
          rotatedSize.height,
        );
      }
      const labelSizesKey = labelSizeTexts.join(",");
      const extraHeightPx = Math.max(
        0,
        maximumLabelHeightPx - baseLabelHeightPx,
      );
      const currentLayout = this.trackTickLabelsLayout;
      const layoutChanged =
        currentLayout.width !== labelsLayerWidth ||
        currentLayout.heightPx !== maximumLabelHeightPx ||
        currentLayout.extraHeightPx !== extraHeightPx ||
        currentLayout.labelSizesKey !== labelSizesKey;
      if (layoutChanged) {
        this.trackTickLabelsLayout = {
          width: labelsLayerWidth,
          heightPx: maximumLabelHeightPx,
          extraHeightPx,
          labelSizesKey,
        };
      }
      this.applyTrackTickLabelsExtraHeight(extraHeightPx);
    },

    resolveTrackTickLabelStyle(percent, labelElement) {
      const resolvedPercent = Number.isFinite(percent) ? percent : 0;
      const labelsLayer = labelElement.parentElement;
      const labelsLayerWidth =
        this.trackTickLabelsLayout.width ||
        labelsLayer.getBoundingClientRect().width;
      const labelHeight = labelElement.offsetHeight;
      const labelWidth =
        this.trackTickLabelsAngleDegrees === 0
          ? labelElement.getBoundingClientRect().width
          : labelElement.offsetWidth;
      const rotatedSize = this.resolveTrackTickLabelRotatedSize(
        labelWidth,
        labelHeight,
      );
      const centeredAnchor = (labelsLayerWidth * resolvedPercent) / 100;
      const minimumAnchor = rotatedSize.width / 2;
      const maximumAnchor = Math.max(
        labelsLayerWidth - rotatedSize.width / 2,
        minimumAnchor,
      );
      const anchor = Math.min(
        Math.max(centeredAnchor, minimumAnchor),
        maximumAnchor,
      );
      const left = anchor - labelWidth / 2;
      if (this.trackTickLabelsAngleDegrees === 0) {
        return `left: ${left}px`;
      }
      const top = rotatedSize.height / 2 - labelHeight / 2;
      return `left: ${left}px; top: ${top}px; transform: rotate(${this.trackTickLabelsAngleDegrees}deg); transform-origin: center;`;
    },

    init() {
      const angleText = this.$el.dataset.uiRangeSliderTickLabelAngle ?? "0";
      const parsedAngleDegrees = Number(angleText);
      this.trackTickLabelsAngleDegrees = Number.isFinite(parsedAngleDegrees)
        ? parsedAngleDegrees
        : 0;
      this.refreshTrackTickLabelsLayout();
      if (typeof ResizeObserver === "undefined") {
        return;
      }
      this.trackTickLabelsResizeObserver = new ResizeObserver(() => {
        this.refreshTrackTickLabelsLayout();
      });
      this.trackTickLabelsResizeObserver.observe(this.$el);
      const labelElements = this.$el.querySelectorAll(
        "[data-ui-range-slider-track-tick-label]",
      );
      for (const labelElement of labelElements) {
        this.trackTickLabelsResizeObserver.observe(labelElement);
      }
    },

    destroy() {
      this.trackTickLabelsResizeObserver?.disconnect();
      this.trackTickLabelsResizeObserver = null;
    },
  }));
});
