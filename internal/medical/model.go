package medical

// Необязательные значения сохраняют различие между пустой строкой и NULL.
type medicalRecord struct {
	Kind, Title, OccurredOn, NextDueOn string
	ProductName, Notes                 any
}

type passport struct {
	Species             string
	Sex                 string
	BirthDate           string
	Color               string
	DistinguishingMarks string
	MicrochipNumber     string
	OwnerStatus         string
	ShelterName         string
	OwnerName           string
	OwnerPhone          string
}
