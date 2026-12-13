package balance

type adjustment struct {
	ShiftID, UserID, Reason string
	Delta, Revision         int64
}

func (a adjustment) valid() bool {
	return a.ShiftID != "" && a.UserID != "" && a.Revision > 0
}
