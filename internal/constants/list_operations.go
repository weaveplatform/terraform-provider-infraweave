package constants

// ListMode identifies a REST discovery strategy.
type ListMode string

// REST discovery modes select the request shape and pagination strategy.
const (
	ListModeCollection ListMode = "collection"
	ListModeEmbedded   ListMode = "embedded"
	ListModeSearch     ListMode = "search"
	ListModeQuery      ListMode = "query"
	ListModeFiles      ListMode = "files"
	ListModeSingle     ListMode = "single"
)
