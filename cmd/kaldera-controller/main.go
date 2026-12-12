// Command kaldera-controller reconciles InferenceDeployment objects:
// plan → acquire resources through Volcano → deploy Kthena workloads → bind routes.
package main

import (
	"flag"
	"log"
)

func main() {
	metricsAddr := flag.String("metrics-addr", ":8081", "metrics listen address")
	leaderElect := flag.Bool("leader-elect", true, "enable leader election")
	flag.Parse()

	log.Printf("kaldera-controller: reconcilers land in M1 (metrics=%s leaderElect=%v)", *metricsAddr, *leaderElect)
}
