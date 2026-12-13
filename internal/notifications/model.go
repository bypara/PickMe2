package notifications

type notification struct {
	UserID, Source, ResourceID string
	Title, Body, Key           string
}
