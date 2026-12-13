package meetings

// From участвует в условии UPDATE, чтобы не затереть параллельное решение.
type statusChange struct {
	From, To, ScheduledAt string
}

func canReview(from, to string) bool {
	return from == "pending" && (to == "approved" || to == "rejected") || from == "approved" && (to == "completed" || to == "approved")
}
