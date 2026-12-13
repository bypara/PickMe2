package verification

// Binding привязывает операцию к браузеру без сохранения исходной cookie.
type challengeInput struct {
	ID, UserID, Purpose, Target, Binding string
	Version                              int64
}
