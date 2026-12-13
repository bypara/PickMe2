package users

// В хранилище передаём только хеш, исходный пароль остаётся в обработчике.
type newUser struct {
	Name, Email, PasswordHash string
}
