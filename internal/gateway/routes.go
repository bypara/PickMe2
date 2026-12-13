package gateway

import (
	"strconv"
	"strings"
)

type route struct {
	service, method, path, rpc string
	success                    int
	// ! — обязательное поле, ? — параметр строки запроса.
	fields string
}

var routes = []route{
	{"users", "POST", "/api/register", "Register", 201, "!full_name !email !password"},
	{"users", "GET", "/api/me", "GetUser", 200, ""},
	{"users", "GET", "/api/users", "ListUsers", 200, "?limit ?cursor ?role"},
	{"users", "GET", "/api/users/{id}", "GetUser", 200, ""},
	{"users", "PATCH", "/api/users/{id}", "UpdateUser", 200, "full_name role email_reminders"},
	{"users", "DELETE", "/api/users/{id}", "DeactivateUser", 204, ""},
	{"sessions", "POST", "/api/login", "Login", 202, "!email !password"},
	{"sessions", "GET", "/api/session", "ValidateSession", 200, ""},
	{"sessions", "POST", "/api/logout", "Logout", 204, ""},
	{"verification", "POST", "/api/email-verification", "BeginEmailVerification", 202, "!email"},
	{"verification", "POST", "/api/email-verification/confirm", "ConfirmEmailVerification", 200, "!challenge_id !code"},
	{"verification", "POST", "/api/login/confirm", "ConfirmLogin", 200, "!challenge_id !code"},
	{"verification", "POST", "/api/me/password-change", "BeginPasswordChange", 202, "!current_password"},
	{"verification", "POST", "/api/me/password-change/confirm", "ConfirmPasswordChange", 200, "!challenge_id !code !new_password"},
	{"verification", "POST", "/api/password-reset", "BeginPasswordReset", 202, "!email"},
	{"verification", "POST", "/api/password-reset/confirm", "ConfirmPasswordReset", 200, "!challenge_id !code !new_password"},
	{"verification", "POST", "/api/me/email-change", "BeginEmailChange", 202, "!current_password !new_email"},
	{"verification", "POST", "/api/me/email-change/confirm-current", "ConfirmCurrentEmail", 202, "!challenge_id !code"},
	{"verification", "POST", "/api/me/email-change/confirm", "ConfirmNewEmail", 200, "!challenge_id !code"},
	{"verification", "POST", "/api/auth-challenges/{id}/resend", "ResendCode", 202, ""},
	{"animals", "POST", "/api/animals", "CreateAnimal", 201, "!name !breed !found_location"},
	{"animals", "GET", "/api/animals", "ListAnimals", 200, "?q ?status ?limit ?cursor"},
	{"animals", "GET", "/api/animals/{id}", "GetAnimal", 200, ""},
	{"animals", "GET", "/api/animals/{id}/details", "AnimalDetails", 200, ""},
	{"animals", "PATCH", "/api/animals/{id}", "UpdateAnimal", 200, "name breed found_location status"},
	{"animals", "DELETE", "/api/animals/{id}", "ArchiveAnimal", 204, ""},
	{"photos", "POST", "/api/animals/{id}/photo", "CreatePhoto", 201, "!photo"},
	{"photos", "PUT", "/api/animals/{id}/photo", "ReplacePhoto", 200, "!photo"},
	{"photos", "GET", "/api/animals/{id}/photo", "GetPhoto", 200, ""},
	{"photos", "DELETE", "/api/animals/{id}/photo", "DeletePhoto", 204, ""},
	{"medical", "PUT", "/api/animals/{id}/medical-book/profile", "PutProfile", 204, "!species sex color birth_date distinguishing_marks microchip_number owner_status shelter_name owner_name owner_phone"},
	{"medical", "GET", "/api/animals/{id}/medical-book", "GetMedicalBook", 200, ""},
	{"medical", "POST", "/api/animals/{id}/medical-book/records", "CreateMedicalRecord", 201, "!record_type !occurred_on !title notes product_name next_due_on"},
	{"medical", "POST", "/api/animals/{id}/medical-records", "CreateMedicalRecord", 201, "!record_type !procedure_date !description next_procedure_date"},
	{"medical", "GET", "/api/animals/{id}/medical-records", "ListMedicalRecords", 200, "?limit ?cursor"},
	{"medical", "GET", "/api/medical-records/{id}", "GetMedicalRecord", 200, ""},
	{"medical", "PATCH", "/api/medical-records/{id}", "UpdateMedicalRecord", 200, "record_type occurred_on title notes product_name next_due_on description procedure_date next_procedure_date"},
	{"medical", "DELETE", "/api/medical-records/{id}", "DeleteMedicalRecord", 204, ""},
	{"care", "POST", "/api/animals/{id}/care-tasks", "CreateCareTask", 201, "!title description due_at"},
	{"care", "GET", "/api/animals/{id}/care-tasks", "ListCareTasks", 200, "?completed ?limit ?cursor"},
	{"care", "GET", "/api/care-tasks/{id}", "GetCareTask", 200, ""},
	{"care", "PATCH", "/api/care-tasks/{id}", "UpdateCareTask", 200, "title description due_at"},
	{"care", "PUT", "/api/care-tasks/{id}/completion", "CompleteCareTask", 200, ""},
	{"care", "DELETE", "/api/care-tasks/{id}/completion", "ReopenCareTask", 204, ""},
	{"care", "DELETE", "/api/care-tasks/{id}", "DeleteCareTask", 204, ""},
	{"meetings", "POST", "/api/animals/{id}/meeting-requests", "CreateMeetingRequest", 201, "!preferred_at comment"},
	{"meetings", "GET", "/api/meeting-requests", "ListMeetingRequests", 200, "?status ?animal_id ?limit ?cursor"},
	{"meetings", "GET", "/api/meeting-requests/{id}", "GetMeetingRequest", 200, ""},
	{"meetings", "PATCH", "/api/meeting-requests/{id}", "UpdateMeetingRequest", 200, "preferred_at scheduled_at status comment"},
	{"meetings", "DELETE", "/api/meeting-requests/{id}", "CancelMeetingRequest", 204, ""},
	{"shifts", "POST", "/api/shifts", "CreateShift", 201, "!user_id !planned_start !planned_end"},
	{"shifts", "GET", "/api/shifts", "ListShifts", 200, "?from ?to ?user_id ?limit ?cursor"},
	{"shifts", "GET", "/api/shifts/{id}", "GetShift", 200, ""},
	{"shifts", "PATCH", "/api/shifts/{id}", "UpdateShift", 200, "planned_start planned_end checked_in_at checked_out_at reason"},
	{"shifts", "DELETE", "/api/shifts/{id}", "CancelShift", 204, ""},
	{"shifts", "POST", "/api/shifts/{id}/check-in", "CheckIn", 200, ""},
	{"shifts", "POST", "/api/shifts/{id}/check-out", "CheckOut", 200, ""},
	{"shifts", "GET", "/api/me/attendance-notices", "GetAttendanceNotices", 200, "?limit ?cursor"},
	{"balance", "GET", "/api/me/time-balance", "GetTimeBalance", 200, ""},
	{"balance", "GET", "/api/me/time-adjustments", "ListTimeAdjustments", 200, "?limit ?cursor"},
	{"balance", "GET", "/api/users/{id}/time-balance", "GetTimeBalance", 200, ""},
	{"balance", "GET", "/api/users/{id}/time-adjustments", "ListTimeAdjustments", 200, "?limit ?cursor"},
	{"notifications", "GET", "/api/me/notifications", "ListNotifications", 200, "?unread ?limit ?cursor"},
	{"notifications", "GET", "/api/me/notifications/{id}", "GetNotification", 200, ""},
	{"notifications", "GET", "/api/me/notifications/unread-count", "GetUnreadCount", 200, ""},
	{"notifications", "PATCH", "/api/me/notifications/{id}", "MarkNotificationRead", 200, "read"},
	{"notifications", "POST", "/api/me/notifications/read-all", "MarkAllNotificationsRead", 200, "!cutoff"},
	{"notifications", "DELETE", "/api/me/notifications/{id}", "HideNotification", 204, ""},
	{"email", "GET", "/api/admin/email-messages", "ListEmailMessages", 200, "?status ?limit ?cursor"},
	{"email", "POST", "/api/admin/email-messages/{id}/retry", "RetryEmail", 202, ""},
}

type object = map[string]any

func schema(field string) object {
	switch field {
	case "photo":
		return object{"type": "string", "format": "binary"}
	case "email_reminders", "read", "unread", "completed":
		return object{"type": "boolean"}
	case "limit":
		return object{"type": "integer", "minimum": 1, "maximum": 100}
	case "birth_date", "occurred_on", "next_due_on", "procedure_date", "next_procedure_date":
		return object{"type": "string", "format": "date", "nullable": true}
	case "from", "to", "cutoff", "planned_start", "planned_end":
		return object{"type": "string", "format": "date-time"}
	}
	if strings.HasSuffix(field, "_at") {
		return object{"type": "string", "format": "date-time", "nullable": true}
	}
	if strings.HasSuffix(field, "password") {
		return object{"type": "string", "format": "password", "writeOnly": true}
	}
	return object{"type": "string"}
}

func spec() object {
	paths := object{}
	all := append([]route{{"gateway", "GET", "/api/health", "Health", 200, ""}, {"gateway", "GET", "/api/ready", "Ready", 200, ""}}, routes...)
	for _, r := range all {
		if paths[r.path] == nil {
			paths[r.path] = object{}
		}
		op := object{"tags": []string{r.service}, "summary": r.rpc}
		paths[r.path].(object)[strings.ToLower(r.method)] = op
		var params []object
		if strings.Contains(r.path, "{id}") {
			params = append(params, object{"in": "path", "name": "id", "required": true, "schema": schema("id")})
		}
		props := object{}
		var required []string
		media := "application/json"
		for _, token := range strings.Fields(r.fields) {
			key := strings.TrimLeft(token, "!?")
			if token[0] == '?' {
				params = append(params, object{"in": "query", "name": key, "schema": schema(key)})
				continue
			}
			if token[0] == '!' {
				required = append(required, key)
			}
			if key == "photo" {
				media = "multipart/form-data"
			}
			props[key] = schema(key)
		}
		if len(params) > 0 {
			op["parameters"] = params
		}
		if len(props) > 0 {
			body := object{"type": "object", "properties": props, "additionalProperties": false}
			if len(required) > 0 {
				body["required"] = required
			}
			op["requestBody"] = object{"required": len(required) > 0, "content": object{media: object{"schema": body}}}
		}
		ok := object{"description": "Успешный ответ"}
		if r.rpc == "GetPhoto" {
			file := object{"schema": schema("photo")}
			ok["content"] = object{"image/jpeg": file, "image/png": file}
		} else if r.success != 204 {
			result := object{"type": "object", "additionalProperties": true}
			if strings.HasPrefix(r.rpc, "List") || r.rpc == "GetAttendanceNotices" {
				result["properties"] = object{"items": object{"type": "array", "items": object{"type": "object"}}, "next_cursor": schema("cursor")}
			}
			ok["content"] = object{"application/json": object{"schema": result}}
		}
		op["responses"] = object{strconv.Itoa(r.success): ok, "default": object{"description": "Ошибка запроса", "content": object{"application/json": object{"schema": object{"type": "object", "properties": object{"error": object{"type": "object", "properties": object{"code": schema("code"), "message": schema("message"), "fields": object{"type": "object"}}}}}}}}}
	}
	return object{"openapi": "3.0.3", "info": object{"title": "PickMe2", "version": "1.0.0", "description": "Вход по коду устанавливает cookie pickme_session. ID передаются строками. Для продолжения списка передайте next_cursor в параметре cursor."}, "paths": paths}
}
