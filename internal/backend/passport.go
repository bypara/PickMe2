package backend

import (
	"time"
)

func init() {
	handle("HasMedicalBook", "animals", func(r *request) (data, error) {
		return r.one(`SELECT EXISTS(SELECT 1 FROM animal_medical_profiles WHERE animal_id=$1)
   OR EXISTS(SELECT 1 FROM medical_records WHERE animal_id=$1 AND deleted_at IS NULL) AS exists`, r.id)
	})
	handle("PutProfile", "member", putProfile)
}

func pastDate(s string) bool {
	t, err := time.Parse(time.DateOnly, s)
	return err == nil && !t.After(time.Now())
}

func putProfile(r *request) (data, error) {
	if err := r.animal(r.id, false); err != nil {
		return nil, err
	}
	if !length(r.get("species"), 1, 100) {
		return nil, invalid("species")
	}
	if birth := r.get("birth_date"); birth != "" && !pastDate(birth) {
		return nil, invalid("birth_date")
	}
	if r.get("owner_status") != "private" {
		delete(r.in, "owner_name")
		delete(r.in, "owner_phone")
	}
	if r.get("owner_status") != "shelter" {
		delete(r.in, "shelter_name")
	}
	return nil, r.exec(`INSERT INTO animal_medical_profiles
 (animal_id,species,sex,birth_date,color,distinguishing_marks,microchip_number,owner_status,shelter_name,owner_name,owner_phone)
 VALUES($1,$2,coalesce(nullif($3,''),'unknown'),nullif($4,'')::date,$5,$6,nullif($7,''),coalesce(nullif($8,''),'unknown'),$9,$10,$11)
 ON CONFLICT(animal_id) DO UPDATE SET species=excluded.species,sex=excluded.sex,birth_date=excluded.birth_date,
 color=excluded.color,distinguishing_marks=excluded.distinguishing_marks,microchip_number=excluded.microchip_number,
 owner_status=excluded.owner_status,shelter_name=excluded.shelter_name,owner_name=excluded.owner_name,owner_phone=excluded.owner_phone`,
		r.id, r.get("species"), r.get("sex"), r.get("birth_date"), r.get("color"), r.get("distinguishing_marks"), r.get("microchip_number"),
		r.get("owner_status"), r.get("shelter_name"), r.get("owner_name"), r.get("owner_phone"))
}
