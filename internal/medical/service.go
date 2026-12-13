package medical

import (
	"strings"
	"time"

	"github.com/bypara/PickMe2/internal/animalclient"
	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
)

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
	p := passport{
		Species:             r.Get("species"),
		Sex:                 r.Get("sex"),
		BirthDate:           r.Get("birth_date"),
		Color:               r.Get("color"),
		DistinguishingMarks: r.Get("distinguishing_marks"),
		MicrochipNumber:     r.Get("microchip_number"),
		OwnerStatus:         r.Get("owner_status"),
		ShelterName:         r.Get("shelter_name"),
		OwnerName:           r.Get("owner_name"),
		OwnerPhone:          r.Get("owner_phone"),
	}
	return nil, upsertProfile(r.Store(), r.ID, p)
}

func deleteMedicalRecord(r *service.Request) (rpc.Data, error) {
	if _, err := record(r); err != nil {
		return nil, err
	}
	return nil, hideRecord(r.Store(), r.ID)
}

func record(r *service.Request) (rpc.Data, error) {
	row, err := findRecord(r.Store(), r.ID)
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
	profile, err := findProfile(r.Store(), r.ID)
	if err != nil && rpc.Public(err).Status != 404 {
		return nil, err
	}
	records, err := medicalRows(r.Store(), r.ID, r.Get("cursor"), 0)
	if err != nil {
		return nil, err
	}
	return rpc.Data{"animal": pet, "profile": profile, "records": records}, nil
}

func history(r *service.Request) (rpc.Data, error) {
	if err := animalclient.Check(r, r.ID, false); err != nil {
		return nil, err
	}
	n, err := r.Store().Limit()
	if err != nil {
		return nil, err
	}
	items, err := medicalRows(r.Store(), r.ID, r.Get("cursor"), n+1)
	return service.Page(items, n), err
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
	entry := medicalRecord{Kind: service.Text(m, "record_type"), Title: title, OccurredOn: day, NextDueOn: next, ProductName: m["product_name"], Notes: m["notes"]}
	return writeRecord(r.Store(), r.ID, r.UserID(), r.Method == "UpdateMedicalRecord", entry)
}

func hasMedicalBook(r *service.Request) (rpc.Data, error) {
	return bookExists(r.Store(), r.ID)
}
