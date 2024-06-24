package store

import (
	"strings"
	"time"

	"github.com/gocql/gocql"
)

// NewSession creates a gocql session connected to the ScyllaDB cluster.
func NewSession(hosts, keyspace string) (*gocql.Session, error) {
	cluster := gocql.NewCluster(strings.Split(hosts, ",")...)
	cluster.Keyspace = keyspace
	cluster.Consistency = gocql.Quorum
	cluster.Timeout = 5 * time.Second
	cluster.ConnectTimeout = 10 * time.Second
	return cluster.CreateSession()
}
