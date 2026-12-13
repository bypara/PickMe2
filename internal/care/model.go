package care

// При PATCH отсутствие due_at сохраняет срок, а явный null убирает его.
type taskPatch struct {
	Title, Description any
	DueAt              any
	ChangeDue          bool
}

type newTask struct {
	Title              string
	Description, DueAt any
}
