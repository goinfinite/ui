package uiForm

func statePathEmptyExpressionBuilder(statePath string) string {
	return "(" + statePath + " === '' || " + statePath + " === null || " +
		statePath + " === undefined)"
}
