package medical

import (
	"fmt"

	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
	"github.com/jackc/pgx/v5"
)

func hasMedicalBook(r *service.Request) (rpc.Data, error) {
	return r.One(`SELECT EXISTS(SELECT 1 FROM animal_medical_profiles WHERE animal_id=$1)
   OR EXISTS(SELECT 1 FROM medical_records WHERE animal_id=$1 AND deleted_at IS NULL) AS exists`, r.ID)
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

func upsertProfile(r *service.Request) error {
	return r.Exec(`INSERT INTO animal_medical_profiles
 (animal_id,species,sex,birth_date,color,distinguishing_marks,microchip_number,owner_status,shelter_name,owner_name,owner_phone)
 VALUES($1,$2,coalesce(nullif($3,''),'unknown'),nullif($4,'')::date,$5,$6,nullif($7,''),coalesce(nullif($8,''),'unknown'),$9,$10,$11)
 ON CONFLICT(animal_id) DO UPDATE SET species=excluded.species,sex=excluded.sex,birth_date=excluded.birth_date,
 color=excluded.color,distinguishing_marks=excluded.distinguishing_marks,microchip_number=excluded.microchip_number,
 owner_status=excluded.owner_status,shelter_name=excluded.shelter_name,owner_name=excluded.owner_name,owner_phone=excluded.owner_phone`,
		r.ID, r.Get("species"), r.Get("sex"), r.Get("birth_date"), r.Get("color"), r.Get("distinguishing_marks"), r.Get("microchip_number"),
		r.Get("owner_status"), r.Get("shelter_name"), r.Get("owner_name"), r.Get("owner_phone"))
}

func hideRecord(r *service.Request) error {
	return r.Exec("UPDATE medical_records SET deleted_at=now() WHERE id=$1", r.ID)
}

func findRecord(r *service.Request) (rpc.Data, error) {
	return r.One("SELECT * FROM medical_records WHERE id=$1 AND deleted_at IS NULL", r.ID)
}

func findProfile(r *service.Request) (rpc.Data, error) {
	return r.One("SELECT * FROM animal_medical_profiles WHERE animal_id=$1", r.ID)
}

func writeRecord(r *service.Request, entry medicalRecord) (rpc.Data, error) {
	args := []any{r.ID, entry.Kind, entry.Title, entry.OccurredOn, entry.NextDueOn, entry.ProductName, entry.Notes}
	if r.Method == "UpdateMedicalRecord" {
		return r.One(`UPDATE medical_records SET record_type=$2,title=$3,occurred_on=$4,next_due_on=nullif($5,'')::date,
   product_name=$6,notes=$7 WHERE id=$1 AND deleted_at IS NULL RETURNING *`, args...)
	}
	return r.One(`INSERT INTO medical_records(animal_id,record_type,title,occurred_on,next_due_on,product_name,notes,created_by)
 VALUES($1,$2,$3,$4,nullif($5,'')::date,$6,$7,$8) RETURNING *`, append(args, r.UserID())...)
}
