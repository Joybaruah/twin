package database

import (
	"log"

	"github.com/gocql/gocql"
	"github.com/scylladb/gocqlx/v3"
)

type Database struct {
}

func NewDatabase() *Database {
	return &Database{}
}

func (DB *Database) GetSession() *gocqlx.Session {

	// Create a new cluster configuration for ScyllaDB
	cluster := gocql.NewCluster("127.0.0.1") // Replace with your ScyllaDB address
	cluster.Keyspace = "go_sci"              // Your keyspace
	cluster.Consistency = gocql.Quorum

	// Set the username and password for password authentication
	cluster.Authenticator = gocql.PasswordAuthenticator{
		Username: "gosci", // Replace with your ScyllaDB username
		Password: "gosci", // Replace with your ScyllaDB password
	}

	// Connect to the ScyllaDB cluster
	session, err := gocqlx.WrapSession(cluster.CreateSession())
	if err != nil {
		log.Fatalf("Failed to connect to ScyllaDB: %v", err)
	}

	return &session
}
