package botdb

import (
	"database/sql"
	"encoding/json"
)

type Specialty struct {
	Name     string
	Subjects Subjects
}

type Subjects struct {
	Subjects []string `json:"subjects"`
}

func AddSpecialty(specialty Specialty) error {
	subjects, err := json.Marshal(specialty.Subjects)
	if err != nil {
		return err
	}

	if _, err = db.Exec("INSERT INTO specialties (name, subjects_json) VALUES (:name, :subjects);",
		sql.Named("name", specialty.Name),
		sql.Named("subjects", subjects)); err != nil {
		return err
	}

	return nil
}

func GetAllSpecialtiesJson(page int, page_size int) ([]byte, error) {
	specialties, err := GetAllSpecialties(page, page_size)
	if err != nil {
		return nil, err
	}

	return json.Marshal(specialties)
}

func GetAllSpecialties(page int, page_size int) ([]Specialty, error) {
	var specialties []Specialty

	rows, err := db.Query("SELECT * FROM specialties LIMIT :page_size OFFSET :page_size * (:page - 1);",
		sql.Named("page", page),
		sql.Named("page_size", page_size))
	if err != nil {
		return nil, err
	}

	var i int

	for i = 0; rows.Next(); i++ {
		var subjects_json []byte
		tmp := Specialty{}

		if err := rows.Scan(&tmp.Name, &subjects_json); err != nil {
			return nil, err
		}

		if err := json.Unmarshal(subjects_json, &tmp.Subjects); err != nil {
			return nil, err
		}

		specialties = append(specialties, tmp)
	}

	return specialties, nil
}

func GetSpecialtyByName(name string) (*Specialty, error) {
	specialty := &Specialty{}
	var subjects_json []byte

	row := db.QueryRow("SELECT name, subjects_json FROM specialties WHERE name = :name;",
		sql.Named("name", name))

	if err := row.Scan(&specialty.Name, &subjects_json); err != nil {
		return nil, err
	}

	if err := json.Unmarshal(subjects_json, &specialty.Subjects); err != nil {
		return nil, err
	}

	return specialty, nil
}

func DeleteSpecialtyByName(name string) error {
	_, err := db.Exec("DELETE FROM specialties WHERE name = :name;",
		sql.Named("name", name))

	return err
}
