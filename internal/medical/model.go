package medical

// Необязательные значения сохраняют различие между пустой строкой и NULL.
type medicalRecord struct {
	Kind, Title, OccurredOn, NextDueOn string
	ProductName, Notes                 any
}
