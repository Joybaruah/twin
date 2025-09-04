package things

import (
	"fmt"
	"regexp"
	"strings"
	"twin/m/core"
)

type Fields struct {
}

type States struct {
}

type Thing struct {
	ID     string
	Field  Fields
	States States
}

func NewThing(id string) *Thing {
	return &Thing{
		ID: id,
	}
}

func (t *Thing) GetID() string {
	return t.ID
}

func (t *Thing) validate(Thing) error {

	// Regular expression to match the format group.subgroup:id
	re := regexp.MustCompile(`^[a-zA-Z0-9]+\.[a-zA-Z0-9]+:[a-zA-Z0-9]+$`)

	if !re.MatchString(t.ID) {
		return fmt.Errorf("invalid ID format. Expected format: group.subgroup:id")
	}

	parts := strings.Split(t.ID, ":")
	if len(parts) != 2 {
		return fmt.Errorf("invalid ID format. Expected format: group.subgroup:id")
	}

	groupParts := strings.Split(parts[0], ".")
	if len(groupParts) != 2 {
		return fmt.Errorf("invalid group format in ID. Expected format: group.subgroup")
	}

	return nil

}

func (t *Thing) Save(DB core.DBRepository) error {
	// validate
	err := t.validate(*t)
	if err != nil {
		return err
	}

	DB.Insert(t)
	return nil
}
