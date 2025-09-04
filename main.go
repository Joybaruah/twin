package main

import (
	"fmt"
	"twin/m/core"
	"twin/m/core/things"
	"twin/m/external/database"
)

func main() {
	// Database is an external service.
	DB := database.NewDatabase()

	// Database is injected to ObjectRepository, but here is a catch
	// Injection is verified through Signature, that means
	// If you're swapping your Database, Database service should
	// implement all the signatures for it to be injected.
	// Eg: If DB.Insert() is defined in DB Repository, Database service
	// should have the Insert method implemented, or its not injectable.
	ObjectRepository := core.NewObjectRepository(DB)

	// Here we create a Manageable Object, what does that means?..
	// 'Thing' type implemented all signatures of Object Repository!
	Thing := things.NewThing("device.ths:1")

	// Here we call Create which inserts the Thing
	// to DB..
	err := ObjectRepository.Create(Thing)
	fmt.Println(err)

	// This can also be done to Create a new Thing.
	// But DB has to be passed, why?
	// ObjectRepository is managing the transport layer
	// between an Object and Database, So Thing doesn't have DB
	Thing.ID = "device.ths1"
	err = Thing.Save(DB)
	fmt.Println(err)
}
