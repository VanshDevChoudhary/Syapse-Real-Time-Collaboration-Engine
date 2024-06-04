package main

import (
	"fmt"
	"os"

	"github.com/shivang-goliyan/synapse/internal/config"
)

func main() {
	cfg := config.Load()

	// TODO: connect to ScyllaDB and seed demo data
	fmt.Printf("seed: connecting to %s keyspace=%s\n", cfg.ScyllaHosts, cfg.ScyllaKeyspace)
	fmt.Println("seed: not yet implemented")
	os.Exit(0)
}
