package animals

// Статус новой карточки задаёт база. При редактировании пустые поля сохраняют старые значения.
type animalInput struct {
	Name, Breed, Location, Status string
}
