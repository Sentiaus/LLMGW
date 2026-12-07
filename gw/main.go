package main

import (
	"flag"
	"log"
)

func main() {
	configPath := flag.String("config", "config.yaml", "path to the config file")
	addr := flag.String("addr", ":8080", "address the gateway listens on")
	flag.Parse()

	config, err := loadConfig(*configPath)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("loaded %d backends from %s", len(config.Backends), *configPath)

	// A down backend doesn't stop startup; it may still be loading its model.
	for _, backend := range config.Backends {
		result := checkBackendHealth(backend)
		if result.Status == "up" {
			log.Printf("backend %s (%s) is up", backend.Name, backend.URL)
		} else {
			log.Printf("backend %s (%s) is down: %s", backend.Name, backend.URL, result.Error)
		}
	}

	router := newRouter(config)
	log.Printf("gateway listening on %s", *addr)
	err = router.Run(*addr)
	if err != nil {
		log.Fatal(err)
	}
}
