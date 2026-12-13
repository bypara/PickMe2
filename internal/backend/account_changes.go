package backend

func init() {
	for _, action := range []string{"MarkEmailVerified", "ChangeEmail", "ChangePassword"} {
		handle(action, "verification", applyChange)
	}
}

func applyChange(r *request) (data, error) {
	version, op := number(r.in, "version"), r.get("operation")
	if op == "" || version < 1 {
		return nil, denied()
	}
	u, err := r.one("SELECT email,last_operation,credentials_version FROM users WHERE id=$1 AND active", r.id)
	if err != nil {
		return nil, err
	}
	if u["last_operation"] == op {
		return data{"ok": true}, nil
	}
	if version != number(u, "credentials_version") {
		return nil, conflict()
	}
	if r.method == "MarkEmailVerified" {
		return r.one(`UPDATE users SET email_verified_at=coalesce(email_verified_at,now()),last_operation=$3
   WHERE id=$1 AND credentials_version=$2 AND active RETURNING true AS ok`, r.id, version, op)
	}
	address := text(u, "email")
	col, newValue, template, body := "email", r.get("email"), "email_changed", "Адрес почты изменён."
	if r.method == "ChangePassword" {
		password := text(r.in, "new_password")
		if !length(password, 12, 128) {
			return nil, invalid("new_password")
		}
		col, newValue, template, body = "password_hash", hashPassword(password), "password_changed", "Пароль изменён."
	} else if !validEmail(newValue) || newValue == address {
		return nil, invalid("new_email")
	}
	return r.one("UPDATE users SET "+col+`=$4,credentials_version=credentials_version+1,last_operation=$3,events=events||$5::jsonb
  WHERE id=$1 AND credentials_version=$2 AND active RETURNING true AS ok`, r.id, version, op, newValue, event(r.id, template, "Безопасность аккаунта", body, address))
}
