package constants

// Structured lifecycle log fields, subjects and mapping actions.
const (
	LogFieldJSON                = "json"
	LogFieldError               = "error"
	LogFieldOperation           = "operation"
	LogFieldInitiatingOperation = "initiating_operation"
	LogFieldKind                = "kind"
	LogFieldTypeName            = "type_name"
	LogFieldID                  = "id"
	LogFieldErrorCount          = "error_count"
	LogFieldAttempt             = "attempt"
	LogKindResource             = "resource"
	LogKindDataSource           = "data source"
	LogActionConstruct          = "Construct"
	LogActionMapState           = "MapState"
)
