package uiForm

import "testing"

func TestStatePathEmptyExpressionBuilder(testingHandle *testing.T) {
	expectedExpression := "(roleValue === '' || roleValue === null || roleValue === undefined)"
	actualExpression := statePathEmptyExpressionBuilder("roleValue")
	if actualExpression != expectedExpression {
		testingHandle.Errorf(
			"EmptyExpressionMismatch: got %q, want %q",
			actualExpression, expectedExpression,
		)
	}
}
