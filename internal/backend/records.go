package backend

import (
	"fmt"
	"strings"
	"time"

	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/jackc/pgx/v5"
)

func init() {
	handle("GetMedicalBook", "member", book)
	handle("ListMedicalRecords", "member", history)
	handle("GetMedicalRecord", "member", record)
	handle("CreateMedicalRecord", "member", saveRecord)
	handle("UpdateMedicalRecord", "admin", saveRecord)
	handle("DeleteMedicalRecord", "admin", func(r *request) (data, error) {
		if _, err := record(r); err != nil {
			return nil, err
		}
		return nil, r.exec("UPDATE medical_records SET deleted_at=now() WHERE id=$1", r.id)
	})
}

func record(r *request) (data, error) {
	row, err := r.one("SELECT * FROM medical_records WHERE id=$1 AND deleted_at IS NULL", r.id)
	if err != nil {
		return nil, err
	}
	return row, r.animal(text(row, "animal_id"), false)
}

func book(r *request) (data, error) {
	pet, err := r.call("animals", "GetAnimal", r.id, nil)
	if err != nil {
		return nil, err
	}
	profile, err := r.one("SELECT * FROM animal_medical_profiles WHERE animal_id=$1", r.id)
	if err != nil && rpc.Public(err).Status != 404 {
		return nil, err
	}
	records, err := medicalRows(r, 0)
	if err != nil {
		return nil, err
	}
	return data{"animal": pet, "profile": profile, "records": records}, nil
}

func history(r *request) (data, error) {
	if err := r.animal(r.id, false); err != nil {
		return nil, err
	}
	n, err := r.limit()
	if err != nil {
		return nil, err
	}
	items, err := medicalRows(r, n+1)
	return page(items, n), err
}

func medicalRows(r *request, limit int) ([]data, error) {
	sql := `SELECT * FROM medical_records WHERE animal_id=$1 AND deleted_at IS NULL
 AND ($2='' OR (occurred_on,id) < (SELECT occurred_on,id FROM medical_records WHERE id=nullif($2,'')::bigint AND animal_id=$1))
 ORDER BY occurred_on DESC,id DESC`
	if limit > 0 {
		sql += fmt.Sprintf(" LIMIT %d", limit)
	}
	rows, err := r.db.Query(r, sql, r.id, r.get("cursor"))
	if err != nil {
		return nil, dbError(err)
	}
	return pgx.CollectRows(rows, rowValues)
}

func saveRecord(r *request) (data, error) {
	m := data{}
	if r.method == "UpdateMedicalRecord" {
		old, err := record(r)
		if err != nil {
			return nil, err
		}
		m = old
	} else if err := r.animal(r.id, false); err != nil {
		return nil, err
	}
	for k, v := range r.in {
		m[k] = v
	}
	for alias, k := range map[string]string{"procedure_date": "occurred_on", "next_procedure_date": "next_due_on", "description": "title"} {
		if val, ok := r.in[alias]; ok {
			m[k] = val
		}
	}
	title := strings.TrimSpace(text(m, "title"))
	if !length(title, 1, 250) {
		return nil, invalid("title")
	}
	day, next := text(m, "occurred_on"), text(m, "next_due_on")
	if !pastDate(day) {
		return nil, invalid("occurred_on")
	}
	if next != "" {
		if _, err := time.Parse(time.DateOnly, next); err != nil || next < day {
			return nil, invalid("next_due_on")
		}
	}
	if m["record_type"] == "note" {
		next = ""
		m["product_name"] = nil
	}
	args := []any{r.id, m["record_type"], title, day, next, m["product_name"], m["notes"]}
	if r.method == "UpdateMedicalRecord" {
		return r.one(`UPDATE medical_records SET record_type=$2,title=$3,occurred_on=$4,next_due_on=nullif($5,'')::date,
   product_name=$6,notes=$7 WHERE id=$1 AND deleted_at IS NULL RETURNING *`, args...)
	}
	return r.one(`INSERT INTO medical_records(animal_id,record_type,title,occurred_on,next_due_on,product_name,notes,created_by)
 VALUES($1,$2,$3,$4,nullif($5,'')::date,$6,$7,$8) RETURNING *`, append(args, r.uid())...)
}
