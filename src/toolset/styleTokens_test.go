package uiToolset

import "testing"

func TestBackgroundColorClassResolver(t *testing.T) {
	testCases := []struct {
		name            string
		backgroundColor string
		fallbackClass   string
		want            string
	}{
		{name: "empty takes the fallback", backgroundColor: "", fallbackClass: "bg-neutral-950/20", want: "bg-neutral-950/20"},
		{name: "token is prefixed", backgroundColor: "neutral-800/50", fallbackClass: "bg-neutral-950/20", want: "bg-neutral-800/50"},
		{name: "empty without a fallback stays unset", backgroundColor: "", fallbackClass: "", want: ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			got := BackgroundColorClassResolver(testCase.backgroundColor, testCase.fallbackClass)
			if got != testCase.want {
				t.Errorf("BackgroundColorClassResolver() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestTextColorClassResolver(t *testing.T) {
	testCases := []struct {
		name          string
		textColor     string
		fallbackClass string
		want          string
	}{
		{name: "empty takes the fallback", textColor: "", fallbackClass: "text-neutral-50", want: "text-neutral-50"},
		{name: "token is prefixed", textColor: "secondary-500", fallbackClass: "text-neutral-50", want: "text-secondary-500"},
		{name: "empty without a fallback stays unset", textColor: "", fallbackClass: "", want: ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			got := TextColorClassResolver(testCase.textColor, testCase.fallbackClass)
			if got != testCase.want {
				t.Errorf("TextColorClassResolver() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestBorderColorClassResolver(t *testing.T) {
	testCases := []struct {
		name          string
		borderColor   string
		fallbackClass string
		want          string
	}{
		{name: "empty takes the fallback", borderColor: "", fallbackClass: "border-neutral-50/5", want: "border-neutral-50/5"},
		{name: "token is prefixed", borderColor: "amber-500", fallbackClass: "border-neutral-50/5", want: "border-amber-500"},
		{name: "empty without a fallback stays unset", borderColor: "", fallbackClass: "", want: ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			got := BorderColorClassResolver(testCase.borderColor, testCase.fallbackClass)
			if got != testCase.want {
				t.Errorf("BorderColorClassResolver() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestBorderRadiusTokenResolver(t *testing.T) {
	testCases := []struct {
		name          string
		borderRadius  string
		fallbackToken string
		want          string
	}{
		{name: "empty takes the fallback", borderRadius: "", fallbackToken: BorderRadiusMd, want: BorderRadiusMd},
		{name: "none", borderRadius: BorderRadiusNone, fallbackToken: BorderRadiusMd, want: BorderRadiusNone},
		{name: "xs", borderRadius: BorderRadiusXs, fallbackToken: BorderRadiusMd, want: BorderRadiusXs},
		{name: "sm", borderRadius: BorderRadiusSm, fallbackToken: BorderRadiusMd, want: BorderRadiusSm},
		{name: "md", borderRadius: BorderRadiusMd, fallbackToken: BorderRadiusLg, want: BorderRadiusMd},
		{name: "lg", borderRadius: BorderRadiusLg, fallbackToken: BorderRadiusMd, want: BorderRadiusLg},
		{name: "xl", borderRadius: BorderRadiusXl, fallbackToken: BorderRadiusMd, want: BorderRadiusXl},
		{name: "2xl", borderRadius: BorderRadius2xl, fallbackToken: BorderRadiusMd, want: BorderRadius2xl},
		{name: "3xl", borderRadius: BorderRadius3xl, fallbackToken: BorderRadiusMd, want: BorderRadius3xl},
		{name: "full", borderRadius: BorderRadiusFull, fallbackToken: BorderRadiusMd, want: BorderRadiusFull},
		{name: "unknown takes the fallback", borderRadius: "huge", fallbackToken: BorderRadiusMd, want: BorderRadiusMd},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			got := BorderRadiusTokenResolver(testCase.borderRadius, testCase.fallbackToken)
			if got != testCase.want {
				t.Errorf("BorderRadiusTokenResolver() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestDefaultBorderRadiusResolvers(testingHandle *testing.T) {
	testingHandle.Cleanup(func() {
		SetDefaultBorderRadius("")
	})
	testCases := []struct {
		name          string
		defaultToken  string
		resolver      func() string
		expectedClass string
	}{
		{
			name:          "default token follows xl",
			defaultToken:  BorderRadiusXl,
			resolver:      DefaultBorderRadiusTokenResolver,
			expectedClass: BorderRadiusXl,
		},
		{
			name:         "empty token uses shared default",
			defaultToken: BorderRadiusXl,
			resolver: func() string {
				return BorderRadiusTokenResolver("", BorderRadiusMd)
			},
			expectedClass: BorderRadiusXl,
		},
		{
			name:         "explicit token keeps priority",
			defaultToken: BorderRadiusXl,
			resolver: func() string {
				return BorderRadiusTokenResolver(BorderRadiusSm, BorderRadiusMd)
			},
			expectedClass: BorderRadiusSm,
		},
		{
			name:         "class resolver uses shared default",
			defaultToken: BorderRadiusXl,
			resolver: func() string {
				return BorderRadiusClassResolver("", "rounded")
			},
			expectedClass: "rounded-xl",
		},
		{
			name:         "edge resolver uses shared default",
			defaultToken: BorderRadiusXl,
			resolver: func() string {
				return BorderRadiusEdgeClassResolver("", "l", "rounded-l")
			},
			expectedClass: "rounded-l-xl",
		},
		{
			name:         "rounded shape uses shared default",
			defaultToken: BorderRadiusXl,
			resolver: func() string {
				return ShapeClassResolver(ShapeRounded, "rounded")
			},
			expectedClass: "rounded-xl",
		},
		{
			name:         "empty shape uses shared default",
			defaultToken: BorderRadiusXl,
			resolver: func() string {
				return ShapeClassResolver("", "rounded-full")
			},
			expectedClass: "rounded-xl",
		},
		{
			name:         "circular shape stays circular",
			defaultToken: BorderRadiusXl,
			resolver: func() string {
				return ShapeClassResolver(ShapeCircular, "rounded")
			},
			expectedClass: "rounded-full",
		},
		{
			name:         "none makes classes square",
			defaultToken: BorderRadiusNone,
			resolver: func() string {
				return BorderRadiusClassResolver("", "rounded")
			},
			expectedClass: "rounded-none",
		},
		{
			name:         "none makes edges square",
			defaultToken: BorderRadiusNone,
			resolver: func() string {
				return BorderRadiusEdgeClassResolver("", "t", "rounded-t-md")
			},
			expectedClass: "rounded-t-none",
		},
		{
			name:         "none makes rounded shape square",
			defaultToken: BorderRadiusNone,
			resolver: func() string {
				return ShapeClassResolver(ShapeRounded, "rounded")
			},
			expectedClass: "rounded-none",
		},
		{
			name:          "invalid token resets to fallback",
			defaultToken:  "huge",
			resolver:      DefaultBorderRadiusTokenResolver,
			expectedClass: "",
		},
		{
			name:         "reset restores component fallback",
			defaultToken: "huge",
			resolver: func() string {
				return BorderRadiusClassResolver("", "rounded")
			},
			expectedClass: "rounded",
		},
	}
	for _, testCase := range testCases {
		testingHandle.Run(testCase.name, func(testingHandle *testing.T) {
			SetDefaultBorderRadius(testCase.defaultToken)
			if got := testCase.resolver(); got != testCase.expectedClass {
				testingHandle.Errorf("resolved = %q, want %q", got, testCase.expectedClass)
			}
		})
	}
}

func TestBorderRadiusClassResolver(t *testing.T) {
	testCases := []struct {
		name          string
		borderRadius  string
		fallbackClass string
		want          string
	}{
		{name: "empty takes the fallback", borderRadius: "", fallbackClass: "rounded-lg", want: "rounded-lg"},
		{name: "none", borderRadius: "none", fallbackClass: "rounded-lg", want: "rounded-none"},
		{name: "xs", borderRadius: "xs", fallbackClass: "rounded-lg", want: "rounded-xs"},
		{name: "sm", borderRadius: "sm", fallbackClass: "rounded-lg", want: "rounded-sm"},
		{name: "md", borderRadius: "md", fallbackClass: "rounded-lg", want: "rounded-md"},
		{name: "lg", borderRadius: "lg", fallbackClass: "rounded-lg", want: "rounded-lg"},
		{name: "xl", borderRadius: "xl", fallbackClass: "rounded-lg", want: "rounded-xl"},
		{name: "2xl", borderRadius: "2xl", fallbackClass: "rounded-lg", want: "rounded-2xl"},
		{name: "3xl", borderRadius: "3xl", fallbackClass: "rounded-lg", want: "rounded-3xl"},
		{name: "full", borderRadius: "full", fallbackClass: "rounded-lg", want: "rounded-full"},
		{name: "unknown takes the fallback", borderRadius: "huge", fallbackClass: "rounded-lg", want: "rounded-lg"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			got := BorderRadiusClassResolver(testCase.borderRadius, testCase.fallbackClass)
			if got != testCase.want {
				t.Errorf("BorderRadiusClassResolver() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestShapeClassResolver(t *testing.T) {
	testCases := []struct {
		name          string
		shape         string
		fallbackClass string
		want          string
	}{
		{name: "circular", shape: "circular", fallbackClass: "rounded", want: "rounded-full"},
		{name: "rounded", shape: "rounded", fallbackClass: "rounded-full", want: "rounded"},
		{name: "square", shape: "square", fallbackClass: "rounded", want: "rounded-none"},
		{name: "empty takes the fallback", shape: "", fallbackClass: "rounded-full", want: "rounded-full"},
		{name: "unknown takes the fallback", shape: "hexagon", fallbackClass: "rounded-full", want: "rounded-full"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			got := ShapeClassResolver(testCase.shape, testCase.fallbackClass)
			if got != testCase.want {
				t.Errorf("ShapeClassResolver() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestShadowClassResolver(t *testing.T) {
	testCases := []struct {
		name          string
		shadowSize    string
		fallbackClass string
		want          string
	}{
		{name: "empty takes the fallback", shadowSize: "", fallbackClass: "", want: ""},
		{name: "none", shadowSize: "none", fallbackClass: "", want: "shadow-none"},
		{name: "xs", shadowSize: "xs", fallbackClass: "", want: "shadow-xs"},
		{name: "sm", shadowSize: "sm", fallbackClass: "", want: "shadow-sm"},
		{name: "md", shadowSize: "md", fallbackClass: "", want: "shadow-md"},
		{name: "lg", shadowSize: "lg", fallbackClass: "", want: "shadow-lg"},
		{name: "xl", shadowSize: "xl", fallbackClass: "", want: "shadow-xl"},
		{name: "unknown takes the fallback", shadowSize: "huge", fallbackClass: "", want: ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			got := ShadowClassResolver(testCase.shadowSize, testCase.fallbackClass)
			if got != testCase.want {
				t.Errorf("ShadowClassResolver() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestRingThicknessClassResolver(t *testing.T) {
	testCases := []struct {
		name          string
		ringThickness string
		fallbackClass string
		want          string
	}{
		{name: "xs", ringThickness: "xs", fallbackClass: "ring-0", want: "ring-1"},
		{name: "sm", ringThickness: "sm", fallbackClass: "ring-0", want: "ring-1.5"},
		{name: "md", ringThickness: "md", fallbackClass: "ring-0", want: "ring-2"},
		{name: "lg", ringThickness: "lg", fallbackClass: "ring-0", want: "ring-2.5"},
		{name: "xl", ringThickness: "xl", fallbackClass: "ring-0", want: "ring-3"},
		{name: "empty takes the fallback", ringThickness: "", fallbackClass: "ring-0", want: "ring-0"},
		{name: "unknown takes the fallback", ringThickness: "huge", fallbackClass: "ring-0", want: "ring-0"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			got := RingThicknessClassResolver(testCase.ringThickness, testCase.fallbackClass)
			if got != testCase.want {
				t.Errorf("RingThicknessClassResolver() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestRingClassResolvers(t *testing.T) {
	testCases := []struct {
		name          string
		resolver      func(ringColor, ringThickness string) string
		ringColor     string
		ringThickness string
		want          string
	}{
		{name: "RingClassResolver empty color and thickness render no ring", resolver: RingClassResolver, ringColor: "", ringThickness: "", want: ""},
		{name: "RingClassResolver color without thickness renders no ring", resolver: RingClassResolver, ringColor: "red-500/50", ringThickness: "", want: ""},
		{name: "RingClassResolver thickness without color renders no ring", resolver: RingClassResolver, ringColor: "", ringThickness: "md", want: ""},
		{name: "RingClassResolver xs thickness", resolver: RingClassResolver, ringColor: "red-500/50", ringThickness: "xs", want: "ring-1 ring-red-500/50"},
		{name: "RingClassResolver sm thickness", resolver: RingClassResolver, ringColor: "red-500/50", ringThickness: "sm", want: "ring-1.5 ring-red-500/50"},
		{name: "RingClassResolver md thickness", resolver: RingClassResolver, ringColor: "red-500/50", ringThickness: "md", want: "ring-2 ring-red-500/50"},
		{name: "RingClassResolver lg thickness", resolver: RingClassResolver, ringColor: "red-500/50", ringThickness: "lg", want: "ring-2.5 ring-red-500/50"},
		{name: "RingClassResolver xl thickness", resolver: RingClassResolver, ringColor: "red-500/50", ringThickness: "xl", want: "ring-3 ring-red-500/50"},
		{name: "CompactRingClassResolver empty color renders no ring", resolver: CompactRingClassResolver, ringColor: "", ringThickness: "md", want: ""},
		{name: "CompactRingClassResolver empty thickness defaults to the thin ring", resolver: CompactRingClassResolver, ringColor: "red-500/50", ringThickness: "", want: "ring-1 ring-red-500/50"},
		{name: "CompactRingClassResolver xs thickness", resolver: CompactRingClassResolver, ringColor: "red-500/50", ringThickness: "xs", want: "ring-0.5 ring-red-500/50"},
		{name: "CompactRingClassResolver sm thickness", resolver: CompactRingClassResolver, ringColor: "red-500/50", ringThickness: "sm", want: "ring-1 ring-red-500/50"},
		{name: "CompactRingClassResolver md thickness", resolver: CompactRingClassResolver, ringColor: "red-500/50", ringThickness: "md", want: "ring-1.5 ring-red-500/50"},
		{name: "CompactRingClassResolver lg thickness", resolver: CompactRingClassResolver, ringColor: "red-500/50", ringThickness: "lg", want: "ring-2 ring-red-500/50"},
		{name: "CompactRingClassResolver xl thickness", resolver: CompactRingClassResolver, ringColor: "red-500/50", ringThickness: "xl", want: "ring-2.5 ring-red-500/50"},
		{name: "CompactRingClassResolver unknown thickness defaults to the thin ring", resolver: CompactRingClassResolver, ringColor: "red-500/50", ringThickness: "huge", want: "ring-1 ring-red-500/50"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			got := testCase.resolver(testCase.ringColor, testCase.ringThickness)
			if got != testCase.want {
				t.Errorf("RingClassMismatch: got %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestPaddingClassResolvers(t *testing.T) {
	testCases := []struct {
		name          string
		resolver      func(paddingSize, fallbackClass string) string
		paddingSize   string
		fallbackClass string
		want          string
	}{
		{name: "PaddingClassResolver empty takes the fallback", resolver: PaddingClassResolver, paddingSize: "", fallbackClass: "", want: ""},
		{name: "PaddingClassResolver none", resolver: PaddingClassResolver, paddingSize: "none", fallbackClass: "", want: "p-0"},
		{name: "PaddingClassResolver xs", resolver: PaddingClassResolver, paddingSize: "xs", fallbackClass: "", want: "p-3"},
		{name: "PaddingClassResolver sm", resolver: PaddingClassResolver, paddingSize: "sm", fallbackClass: "", want: "p-4"},
		{name: "PaddingClassResolver md", resolver: PaddingClassResolver, paddingSize: "md", fallbackClass: "", want: "p-5"},
		{name: "PaddingClassResolver lg", resolver: PaddingClassResolver, paddingSize: "lg", fallbackClass: "", want: "p-6"},
		{name: "PaddingClassResolver xl", resolver: PaddingClassResolver, paddingSize: "xl", fallbackClass: "", want: "p-8"},
		{name: "PaddingClassResolver unknown without a fallback stays unset", resolver: PaddingClassResolver, paddingSize: "huge", fallbackClass: "", want: ""},
		{name: "PaddingClassResolver unknown takes the fallback", resolver: PaddingClassResolver, paddingSize: "huge", fallbackClass: "p-5", want: "p-5"},
		{name: "CompactPaddingClassResolver empty takes the fallback", resolver: CompactPaddingClassResolver, paddingSize: "", fallbackClass: "p-3", want: "p-3"},
		{name: "CompactPaddingClassResolver none", resolver: CompactPaddingClassResolver, paddingSize: "none", fallbackClass: "p-3", want: "p-0"},
		{name: "CompactPaddingClassResolver xs", resolver: CompactPaddingClassResolver, paddingSize: "xs", fallbackClass: "p-3", want: "p-1"},
		{name: "CompactPaddingClassResolver sm", resolver: CompactPaddingClassResolver, paddingSize: "sm", fallbackClass: "p-3", want: "p-1.5"},
		{name: "CompactPaddingClassResolver md", resolver: CompactPaddingClassResolver, paddingSize: "md", fallbackClass: "p-3", want: "p-2"},
		{name: "CompactPaddingClassResolver lg", resolver: CompactPaddingClassResolver, paddingSize: "lg", fallbackClass: "p-3", want: "p-2.5"},
		{name: "CompactPaddingClassResolver xl", resolver: CompactPaddingClassResolver, paddingSize: "xl", fallbackClass: "p-3", want: "p-3"},
		{name: "CompactPaddingClassResolver unknown takes the fallback", resolver: CompactPaddingClassResolver, paddingSize: "huge", fallbackClass: "p-2", want: "p-2"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			got := testCase.resolver(testCase.paddingSize, testCase.fallbackClass)
			if got != testCase.want {
				t.Errorf("PaddingClassMismatch: got %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestGapClassResolver(t *testing.T) {
	testCases := []struct {
		name          string
		gapSize       string
		fallbackClass string
		want          string
	}{
		{name: "empty takes the fallback", gapSize: "", fallbackClass: "gap-1", want: "gap-1"},
		{name: "none", gapSize: "none", fallbackClass: "gap-1", want: "gap-0"},
		{name: "xs", gapSize: "xs", fallbackClass: "gap-1", want: "gap-1"},
		{name: "sm", gapSize: "sm", fallbackClass: "gap-1", want: "gap-2"},
		{name: "md", gapSize: "md", fallbackClass: "gap-1", want: "gap-3"},
		{name: "lg", gapSize: "lg", fallbackClass: "gap-1", want: "gap-6"},
		{name: "xl", gapSize: "xl", fallbackClass: "gap-1", want: "gap-8"},
		{name: "unknown takes the fallback", gapSize: "huge", fallbackClass: "gap-1", want: "gap-1"},
		{name: "unknown without a fallback stays unset", gapSize: "huge", fallbackClass: "", want: ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			got := GapClassResolver(testCase.gapSize, testCase.fallbackClass)
			if got != testCase.want {
				t.Errorf("GapClassResolver() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestAnimationClassResolver(t *testing.T) {
	testCases := []struct {
		name          string
		animation     string
		fallbackClass string
		want          string
	}{
		{name: "empty takes the fallback", animation: "", fallbackClass: "animate-spin", want: "animate-spin"},
		{name: "none drops the animation", animation: AnimationNone, fallbackClass: "animate-spin", want: ""},
		{name: "spin", animation: AnimationSpin, fallbackClass: "", want: "animate-spin"},
		{name: "pulse", animation: AnimationPulse, fallbackClass: "", want: "animate-pulse"},
		{name: "bounce", animation: AnimationBounce, fallbackClass: "", want: "animate-bounce"},
		{name: "ping", animation: AnimationPing, fallbackClass: "", want: "animate-ping"},
		{name: "unknown passes through as a custom class", animation: "animate-wiggle", fallbackClass: "animate-spin", want: "animate-wiggle"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			got := AnimationClassResolver(testCase.animation, testCase.fallbackClass)
			if got != testCase.want {
				t.Errorf("AnimationClassResolver() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestNonEmptyClassJoiner(t *testing.T) {
	testCases := []struct {
		name      string
		classList []string
		want      string
	}{
		{name: "empty list", classList: []string{}, want: ""},
		{name: "all empty", classList: []string{"", "", ""}, want: ""},
		{name: "single class", classList: []string{"min-w-7"}, want: "min-w-7"},
		{name: "drops the empty entries", classList: []string{"min-w-7", "", "min-h-7"}, want: "min-w-7 min-h-7"},
		{name: "keeps every class", classList: []string{"a", "b", "c"}, want: "a b c"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			got := NonEmptyClassJoiner(testCase.classList)
			if got != testCase.want {
				t.Errorf("NonEmptyClassJoiner() = %q, want %q", got, testCase.want)
			}
		})
	}
}
