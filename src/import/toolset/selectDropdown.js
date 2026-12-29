const selectDropdownViewportGapPx = 4;
const selectDropdownViewportPaddingPx = 8;

function selectDropdownViewportPositionResolver(
  trigger,
  dropdown,
  configuredMaxHeightPx,
) {
  const triggerRect = trigger.getBoundingClientRect();
  const dropdownBorderHeightPx = Math.max(
    dropdown.offsetHeight - dropdown.clientHeight,
    0,
  );
  const naturalHeightPx = dropdown.scrollHeight + dropdownBorderHeightPx;
  const maximumHeightLimitPx =
    configuredMaxHeightPx > 0 ? configuredMaxHeightPx : naturalHeightPx;
  const desiredHeightPx = Math.min(naturalHeightPx, maximumHeightLimitPx);
  const viewportHeightPx = window.innerHeight;
  const viewportWidthPx = window.innerWidth;
  const spaceBelowPx = Math.max(
    viewportHeightPx -
      triggerRect.bottom -
      selectDropdownViewportGapPx -
      selectDropdownViewportPaddingPx,
    0,
  );
  const spaceAbovePx = Math.max(
    triggerRect.top -
      selectDropdownViewportGapPx -
      selectDropdownViewportPaddingPx,
    0,
  );
  const shouldOpenUpward =
    spaceBelowPx < desiredHeightPx && spaceAbovePx > spaceBelowPx;
  const availableHeightPx = shouldOpenUpward ? spaceAbovePx : spaceBelowPx;
  const renderedHeightPx = Math.min(desiredHeightPx, availableHeightPx);
  const widthPx = Math.min(
    triggerRect.width,
    Math.max(
      viewportWidthPx - selectDropdownViewportPaddingPx * 2,
      selectDropdownViewportPaddingPx,
    ),
  );
  const maximumLeftPx = Math.max(
    viewportWidthPx - selectDropdownViewportPaddingPx - widthPx,
    selectDropdownViewportPaddingPx,
  );
  const leftPx = Math.min(
    Math.max(triggerRect.left, selectDropdownViewportPaddingPx),
    maximumLeftPx,
  );
  const belowTopPx = triggerRect.bottom + selectDropdownViewportGapPx;
  const aboveTopPx =
    triggerRect.top - selectDropdownViewportGapPx - renderedHeightPx;
  const topPx = shouldOpenUpward ? aboveTopPx : belowTopPx;
  return {
    isOpenUpward: shouldOpenUpward,
    style: {
      left: `${Math.round(leftPx)}px`,
      top: `${Math.round(topPx)}px`,
      width: `${Math.round(widthPx)}px`,
      maxHeight: `${Math.max(Math.floor(renderedHeightPx), 0)}px`,
    },
  };
}

function selectDropdownOpenUpwardResolver(trigger, dropdown) {
  if (!trigger || !dropdown) {
    return false;
  }
  return selectDropdownViewportPositionResolver(trigger, dropdown, 0)
    .isOpenUpward;
}

const selectDropdownViewportController = {
  selectDropdownPositionStyle: {},
  selectDropdownBaseMaxHeightPx: null,
  selectDropdownOpeningToken: 0,
  selectDropdownPositionFrameId: null,
  selectDropdownViewportHandler: null,
  selectDropdownResizeObserver: null,

  selectDropdownTriggerElement() {
    return this.$refs.selectTrigger;
  },

  selectDropdownElement() {
    return this.$refs.selectDropdown;
  },

  captureSelectDropdownBaseMaxHeight(dropdown) {
    if (this.selectDropdownBaseMaxHeightPx !== null) {
      return;
    }
    const computedMaxHeightText = getComputedStyle(dropdown).maxHeight;
    if (!computedMaxHeightText.endsWith("px")) {
      this.selectDropdownBaseMaxHeightPx = 0;
      return;
    }
    const computedMaxHeightPx = Number.parseFloat(computedMaxHeightText);
    if (Number.isNaN(computedMaxHeightPx)) {
      this.selectDropdownBaseMaxHeightPx = 0;
      return;
    }
    this.selectDropdownBaseMaxHeightPx = computedMaxHeightPx;
  },

  updateSelectDropdownPosition() {
    const trigger = this.selectDropdownTriggerElement();
    const dropdown = this.selectDropdownElement();
    if (!trigger || !dropdown) {
      return;
    }
    this.captureSelectDropdownBaseMaxHeight(dropdown);
    const resolvedPosition = selectDropdownViewportPositionResolver(
      trigger,
      dropdown,
      this.selectDropdownBaseMaxHeightPx ?? 0,
    );
    this.selectDropdownPositionStyle = resolvedPosition.style;
  },

  scheduleSelectDropdownPositionUpdate() {
    if (this.selectDropdownPositionFrameId !== null) {
      return;
    }
    this.selectDropdownPositionFrameId = requestAnimationFrame(() => {
      this.selectDropdownPositionFrameId = null;
      this.updateSelectDropdownPosition();
    });
  },

  attachSelectDropdownViewportListeners() {
    if (this.selectDropdownViewportHandler !== null) {
      return;
    }
    this.selectDropdownViewportHandler = () =>
      this.scheduleSelectDropdownPositionUpdate();
    window.addEventListener("scroll", this.selectDropdownViewportHandler, true);
    window.addEventListener("resize", this.selectDropdownViewportHandler);
    const trigger = this.selectDropdownTriggerElement();
    if (trigger && typeof ResizeObserver !== "undefined") {
      this.selectDropdownResizeObserver = new ResizeObserver(() =>
        this.scheduleSelectDropdownPositionUpdate(),
      );
      this.selectDropdownResizeObserver.observe(trigger);
    }
  },

  detachSelectDropdownViewportListeners() {
    if (this.selectDropdownViewportHandler !== null) {
      window.removeEventListener(
        "scroll",
        this.selectDropdownViewportHandler,
        true,
      );
      window.removeEventListener("resize", this.selectDropdownViewportHandler);
      this.selectDropdownViewportHandler = null;
    }
    this.selectDropdownResizeObserver?.disconnect();
    this.selectDropdownResizeObserver = null;
    if (this.selectDropdownPositionFrameId !== null) {
      cancelAnimationFrame(this.selectDropdownPositionFrameId);
      this.selectDropdownPositionFrameId = null;
    }
  },

  showDropdownWithViewportPositioning(onPositioned) {
    const openingToken = this.selectDropdownOpeningToken + 1;
    this.selectDropdownOpeningToken = openingToken;
    this.isOpen = true;
    this.$nextTick(() => {
      if (!this.isOpen || openingToken !== this.selectDropdownOpeningToken) {
        return;
      }
      this.updateSelectDropdownPosition();
      this.attachSelectDropdownViewportListeners();
      requestAnimationFrame(() => {
        if (!this.isOpen || openingToken !== this.selectDropdownOpeningToken) {
          return;
        }
        this.updateSelectDropdownPosition();
        onPositioned?.();
      });
    });
  },

  hideDropdownWithViewportPositioning() {
    this.selectDropdownOpeningToken += 1;
    this.isOpen = false;
    this.detachSelectDropdownViewportListeners();
  },

  destroy() {
    this.selectDropdownOpeningToken += 1;
    this.detachSelectDropdownViewportListeners();
  },
};

const selectDropdownController = {
  ...selectDropdownViewportController,

  toggleDropdown() {
    if (this.isOpen) {
      this.closeDropdown();
      return;
    }
    this.openWithOptionFocus();
  },

  openWithOptionFocus() {
    const dropdown = this.$refs.selectDropdown;
    this.showDropdownWithViewportPositioning(() => {
      const checkedOption =
        dropdown.querySelector("input:checked") ??
        dropdown.querySelector("input");
      if (checkedOption !== null) {
        checkedOption.focus();
      }
    });
  },

  closeDropdown() {
    this.hideDropdownWithViewportPositioning();
  },

  focusAdjacentOption(direction) {
    const dropdown = this.$refs.selectDropdown;
    const options = [
      ...dropdown.querySelectorAll(
        'input[type="radio"], input[type="checkbox"]',
      ),
    ];
    if (options.length === 0) {
      return;
    }
    const focusedIndex = options.indexOf(document.activeElement);
    const firstIndex = direction > 0 ? 0 : options.length - 1;
    const steppedIndex = Math.min(
      Math.max(focusedIndex + direction, 0),
      options.length - 1,
    );
    const nextOption = options[focusedIndex === -1 ? firstIndex : steppedIndex];
    nextOption.focus();
    if (nextOption.type === "radio") {
      nextOption.click();
    }
  },

  closeWithFocusReturn() {
    const wasOpen = this.isOpen;
    this.hideDropdownWithViewportPositioning();
    if (!wasOpen) {
      return;
    }
    this.$nextTick(() => this.$refs.selectTrigger.focus());
  },

  commitFocusedOption() {
    const focusedOption = document.activeElement;
    const isOptionFocused =
      focusedOption !== null &&
      this.$refs.selectDropdown.contains(focusedOption) &&
      focusedOption.matches('input[type="radio"], input[type="checkbox"]');
    if (!isOptionFocused) {
      this.closeWithFocusReturn();
      return;
    }
    focusedOption.click();
    this.closeWithFocusReturn();
  },
};
