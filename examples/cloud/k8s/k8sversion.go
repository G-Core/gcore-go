package main

import (
	"context"
	"fmt"
	"log"

	"github.com/G-Core/gcore-go"
	"github.com/G-Core/gcore-go/cloud"
)

func listVersions(client *gcore.Client) []cloud.K8SClusterVersion {
	fmt.Println("\n=== LIST K8S VERSIONS ===")

	var versions []cloud.K8SClusterVersion
	iter := client.Cloud.K8S.Versions.ListAutoPaging(context.Background(), cloud.K8SVersionListParams{})
	for iter.Next() {
		v := iter.Current()
		versions = append(versions, v)
		fmt.Printf("  %d. Version: %s\n", len(versions), v.Version)
	}
	if err := iter.Err(); err != nil {
		log.Fatalf("Error listing k8s versions: %v", err)
	}

	fmt.Printf("Total k8s versions: %d\n", len(versions))
	fmt.Println("=========================")
	return versions
}

func pickCreateVersion(versions []cloud.K8SClusterVersion) string {
	if len(versions) == 0 {
		log.Fatalf("No k8s versions available for cluster creation")
	}
	// The API returns versions in ascending order. Pick the penultimate
	// version when possible so the example always has a newer version to
	// upgrade to later. Fall back to the only available version otherwise.
	idx := max(len(versions)-2, 0)
	picked := versions[idx].Version
	fmt.Printf("Selected k8s version for creation: %s\n", picked)
	return picked
}
