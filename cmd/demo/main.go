package main

import (
	"fmt"
	"log"
	"time"

	"github.com/simoouahbiGHALINOA/eco-backup-disaster-recovery/internal/manifest"
)

func main() {
	items, err := manifest.Plan(manifest.Snapshot{
		ID: "demo", CreatedAt: time.Now(),
		Files: map[string]string{
			"database/snapshot.bin": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, item := range items {
		fmt.Printf("planned restore: %s\n", item.Path)
	}
}
