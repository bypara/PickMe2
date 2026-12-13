package backend

func init() {
	handle("CreateAnimal", "member", saveAnimal)
	handle("UpdateAnimal", "member", saveAnimal)
	handle("ArchiveAnimal", "admin", func(r *request) (data, error) {
		return nil, r.exec("UPDATE animals SET archived_at=coalesce(archived_at,now()) WHERE id=$1", r.id)
	})
}

func saveAnimal(r *request) (data, error) {
	for field, max := range map[string]int{"name": 100, "breed": 100, "found_location": 255, "status": 20} {
		if _, ok := r.in[field]; ok && !length(r.get(field), 1, max) {
			return nil, invalid(field)
		}
	}
	if r.id == "" {
		return r.one("INSERT INTO animals(name,breed,found_location,created_by) VALUES($1,$2,$3,$4) RETURNING "+animalFields, r.get("name"), r.get("breed"), r.get("found_location"), r.uid())
	}
	return r.one(`UPDATE animals SET name=coalesce(nullif($2,''),name), breed=coalesce(nullif($3,''),breed),
 found_location=coalesce(nullif($4,''),found_location),status=coalesce(nullif($5,''),status)
 WHERE id=$1 AND archived_at IS NULL RETURNING `+animalFields, r.id, r.get("name"), r.get("breed"), r.get("found_location"), r.get("status"))
}
