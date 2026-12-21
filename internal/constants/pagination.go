package constants

// Pagination keys shared by collection and search requests.
const (
	DefaultSearchPageSize = 100
	CursorParameter       = "cursor"
	NextCursorField       = "nextCursor"
	ItemsField            = "items"
	PageInfoField         = "pageInfo"
	EndCursorField        = "endCursor"
	HasNextPageField      = "hasNextPage"
)
