package layout

// WidgetAllowsMultiDims reports whether a widget type accepts multiple Netdata dimensions.
func WidgetAllowsMultiDims(t WidgetType) bool {
	return t == WidgetHistogram || t == WidgetLine
}

// WidgetAllowsMultiExpr reports whether a widget type accepts multi-line expressions.
func WidgetAllowsMultiExpr(t WidgetType) bool {
	return t == WidgetHistogram || t == WidgetLine
}
