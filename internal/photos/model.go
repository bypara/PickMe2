package photos

// Тип содержимого определяется декодером после проверки изображения.
type imageFile struct {
	ContentType string
	Content     []byte
}
