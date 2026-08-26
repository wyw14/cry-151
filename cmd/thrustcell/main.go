package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/wyw14/cry-151/internal/api"
	"github.com/wyw14/cry-151/internal/service"
)

func main() {
	address := flag.String("addr", "127.0.0.1:21251", "HTTP listen address")
	dataDirectory := flag.String("data", filepath.Join("var", "thrustcell"), "persistent data directory")
	webRoot := flag.String("web", "web", "web asset directory")
	flag.Parse()
	if err := run(*address, *dataDirectory, *webRoot); err != nil {
		log.Fatal(err)
	}
}

func run(address, dataDirectory, webRoot string) error {
	rootContext, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	runtime, err := service.Open(rootContext, service.Config{
		DataDirectory: dataDirectory,
		StandID:       "stand-alpha",
		EngineFamily:  "TC-A",
	})
	if err != nil {
		return err
	}
	runtime.Start(rootContext)
	defer runtime.Close()
	apiServer := api.NewServer(runtime, webRoot)
	server := &http.Server{
		Addr:              address,
		Handler:           apiServer.Router(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	errorChannel := make(chan error, 1)
	go func() {
		fmt.Printf("ThrustCell listening on http://%s\n", address)
		errorChannel <- server.ListenAndServe()
	}()
	select {
	case <-rootContext.Done():
		shutdownContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(shutdownContext)
	case err := <-errorChannel:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}
