package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"cachify/internal/cache"
	"cachify/internal/proxy"
)

var globalCache = cache.NewCache()

func main() { 
	portPtr := flag.Int("port", 0, "The port on which the caching proxy server will run.")
	originPtr := flag.String("origin", "", "The URL of the server to which the requests will be forwarded (e.g., http://dummyjson.com).")
	clearCachePtr := flag.Bool("clear-cache", false, "Flag to clear the in-memory cache and exit.")

	flag.Parse()

	if *clearCachePtr {
		log.Println("--- Cache Clearing Mode ---")

		globalCache.Clear()
		fmt.Println("In-memory cache cleared successfully")
		fmt.Println("Note: This clears the runtime cache. For persistent cache clearing, this command would target a disk file or external service.")
	}

	if *portPtr == 0 || *originPtr == "" { 
		fmt.Println("Error: Both --port and --origin are reguired to start the server.")
		fmt.Println("Usage: cachify --port <number> --origin <url>")
		flag.Usage()
		os.Exit(1)
	}

	originURL := *originPtr
	listenAddr := fmt.Sprintf(":%d", *portPtr)

	proxyHandler, err := proxy.NewCachingProxy(originURL, globalCache)
	if err != nil {
		log.Fatalf("Error setting up proxy: %v", err)
	}

	log.Printf("--- Caching Proxy Server Starting ---")
	log.Printf("Proxy Server listening on: http://localhost%s", listenAddr)
	log.Printf("Forwarding requests to OriginL %s", originURL)

	log.Printf("Test with curl -I http://localhost%s/products/1", listenAddr)

	if err := http.ListenAndServe(listenAddr, proxyHandler); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}