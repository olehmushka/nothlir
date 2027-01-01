package postgres

// These let a test ask the database for the plan of the same query that the store sends.
const (
	SelectListPart     = selectListPart
	SelectFilteredPart = selectFilteredPart
	SelectIsAncestor   = selectIsAncestor
	SelectParentagesOf = selectParentagesOf
	SelectUnionsOf     = selectUnionsOf
	SelectAddedFirst   = selectAddedFirst
	SelectDeletedPart  = selectDeletedPart
)
