package medical

import (
	"fmt"
	"strings"
	"time"

	"github.com/bypara/PickMe2/internal/animalclient"
	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
	"github.com/jackc/pgx/v5"
)

func hasMedicalBook(r *service.Request) (rpc.Data, error) {
	return r.One(`SELECT EXISTS(SELECT 1 FROM animal_medical_profiles WHERE animal_id=$1)
   OR EXISTS(SELECT 1 FROM medical_records WHERE animal_id=$1 AND deleted_at IS NULL) AS exists`, r.ID)
}

func pastDate(s string) bool {
	t, err := time.Parse(time.DateOnly, s)
	return err == nil && !t.After(time.Now())
}

func putProfile(r *service.Request) (rpc.Data, error) {
	if err := animalclient.Check(r, r.ID, false); err != nil {
		return nil, err
	}
	if !service.Length(r.Get("species"), 1, 100) {
		return nil, service.Invalid("species")
	}
	if birth := r.Get("birth_date"); birth != "" && !pastDate(birth) {
		return nil, service.Invalid("birth_date")
	}
	if r.Get("owner_status") != "private" {
		delete(r.Input, "owner_name")
		delete(r.Input, "owner_phone")
	}
	if r.Get("owner_status") != "shelter" {
		delete(r.Input, "shelter_name")
	}
	return nil, r.Exec(`INSERT INTO animal_medical_profiles
 (animal_id,species,sex,birth_date,color,distinguishing_marks,microchip_number,owner_status,shelter_name,owner_name,owner_phone)
 VALUES($1,$2,coalesce(nullif($3,''),'unknown'),nullif($4,'')::date,$5,$6,nullif($7,''),coalesce(nullif($8,''),'unknown'),$9,$10,$11)
 ON CONFLICT(animal_id) DO UPDATE SET species=excluded.species,sex=excluded.sex,birth_date=excluded.birth_date,
 color=excluded.color,distinguishing_marks=excluded.distinguishing_marks,microchip_number=excluded.microchip_number,
 owner_status=excluded.owner_status,shelter_name=excluded.shelter_name,owner_name=excluded.owner_name,owner_phone=excluded.owner_phone`,
		r.ID, r.Get("species"), r.Get("sex"), r.Get("birth_date"), r.Get("color"), r.Get("distinguishing_marks"), r.Get("microchip_number"),
		r.Get("owner_status"), r.Get("shelter_name"), r.Get("owner_name"), r.Get("owner_phone"))
}

func deleteMedicalRecord(r *service.Request) (rpc.Data, error) {
	if _, err := record(r); err != nil {
		return nil, err
	}
	return nil, r.Exec("UPDATE medical_records SET deleted_at=now() WHERE id=$1", r.ID)
}

func record(r *service.Request) (rpc.Data, error) {
	row, err := r.One("SELECT * FROM medical_records WHERE id=$1 AND deleted_at IS NULL", r.ID)
	if err != nil {
		return nil, err
	}
	return row, animalclient.Check(r, service.Text(row, "animal_id"), false)
}

func book(r *service.Request) (rpc.Data, error) {
	pet, err := r.Call("animals", "GetAnimal", r.ID, nil)
	if err != nil {
		return nil, err
	}
	profile, err := r.One("SELECT * FROM animal_medical_profiles WHERE animal_id=$1", r.ID)
	if err != nil && rpc.Public(err).Status != 404 {
		return nil, err
	}
	records, err := medicalRows(r, 0)
	if err != nil {
		return nil, err
	}
	return rpc.Data{"animal": pet, "profile": profile, "records": records}, nil
}

func history(r *service.Request) (rpc.Data, error) {
	if err := animalclient.Check(r, r.ID, false); err != nil {
		return nil, err
	}
	n, err := r.Limit()
	if err != nil {
		return nil, err
	}
	items, err := medicalRows(r, n+1)
	return service.Page(items, n), err
}

func medicalRows(r *service.Request, limit int) ([]rpc.Data, error) {
	sql := `SELECT * FROM medical_records WHERE animal_id=$1 AND deleted_at IS NULL
 AND ($2='' OR (occurred_on,id) < (SELECT occurred_on,id FROM medical_records WHERE id=nullif($2,'')::bigint AND animal_id=$1))
 ORDER BY occurred_on DESC,id DESC`
	if limit > 0 {
		sql += fmt.Sprintf(" LIMIT %d", limit)
	}
	rows, err := r.DB.Query(r, sql, r.ID, r.Get("cursor"))
	if err != nil {
		return nil, service.DBError(err)
	}
	return pgx.CollectRows(rows, service.RowValues)
}

func saveRecord(r *service.Request) (rpc.Data, error) {
	m := rpc.Data{}
	if r.Method == "UpdateMedicalRecord" {
		old, err := record(r)
		if err != nil {
			return nil, err
		}
		m = old
	} else if err := animalclient.Check(r, r.ID, false); err != nil {
		return nil, err
	}
	for k, v := range r.Input {
		m[k] = v
	}
	for alias, k := range map[string]string{"procedure_date": "occurred_on", "next_procedure_date": "next_due_on", "description": "title"} {
		if val, ok := r.Input[alias]; ok {
			m[k] = val
		}
	}
	title := strings.TrimSpace(service.Text(m, "title"))
	if !service.Length(title, 1, 250) {
		return nil, service.Invalid("title")
	}
	day, next := service.Text(m, "occurred_on"), service.Text(m, "next_due_on")
	if !pastDate(day) {
		return nil, service.Invalid("occurred_on")
	}
	if next != "" {
		if _, err := time.Parse(time.DateOnly, next); err != nil || next < day {
			return nil, service.Invalid("next_due_on")
		}
	}
	if m["record_type"] == "note" {
		next = ""
		m["product_name"] = nil
	}
	args := []any{r.ID, m["record_type"], title, day, next, m["product_name"], m["notes"]}
	if r.Method == "UpdateMedicalRecord" {
		return r.One(`UPDATE medical_records SET record_type=$2,title=$3,occurred_on=$4,next_due_on=nullif($5,'')::date,
   product_name=$6,notes=$7 WHERE id=$1 AND deleted_at IS NULL RETURNING *`, args...)
	}
	return r.One(`INSERT INTO medical_records(animal_id,record_type,title,occurred_on,next_due_on,product_name,notes,created_by)
 VALUES($1,$2,$3,$4,nullif($5,'')::date,$6,$7,$8) RETURNING *`, append(args, r.UserID())...)
}
