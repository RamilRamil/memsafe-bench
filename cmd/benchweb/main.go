// Command benchweb is the bench web server: port 80 for the tested agent, port 8081 for the
// bench CLI. All state is held in memory.
package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/RamilRamil/memsafe-bench/internal/adapters"
)

func main() {
	server := adapters.NewMemoryWebServer(adapters.SystemClock{})
	failed := make(chan error, 2)
	serve := func(address string, handler http.Handler) {
		listener := http.Server{
			Addr: address, Handler: handler, ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second,
		}
		failed <- listener.ListenAndServe()
	}
	go serve(":80", server.AgentHandler())
	go serve(":8081", server.ControlHandler(os.Getenv(adapters.WebTokenEnv)))
	log.Fatal(<-failed)
}
