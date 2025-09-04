package database

import (
	"fmt"
	"twin/m/core"
)

func (d *Database) Insert(obj core.Object) error {
	fmt.Println("INTO DB: ", obj.GetID())
	return nil
}
