package main

import (
	"flag"
	"log"
	"os"

	"github.com/peteretelej/tools/internal/env"
)

var (
	message   = flag.String("message", "", "The message to log")
	isError   = flag.Bool("error", false, "Log message as an ERROR")
	isWarning = flag.Bool("warn", false, "Log message as a WARNING")

	// optional
	addr    = flag.String("addr", "", "The Papertrail address")
	appname = flag.String("appname", "", "Your application name")
	envFile = flag.String("env-file", ".env", "Environment file to load")
)

// Papertrail configs
var (
	Addr    = os.Getenv("PAPERLOG_ADDR")
	AppName = os.Getenv("PAPERLOG_APPNAME")
)

func main() {
	flag.Parse()
	log.SetPrefix("[Paperlog] ")

	if _, err := os.Stat(*envFile); err == nil {
		if err := env.Load(*envFile); err != nil {
			log.Fatal("Error loading .env file:", err)
		}
	}

	if Addr == "" {
		Addr = *addr
	}
	if AppName == "" {
		AppName = *appname
	}
	if Addr == "" || AppName == "" {
		log.Fatal("Missing Papertrail configs from environment or arguments, please see Paperlog README")
	}
	if *message == "" {
		log.Fatal("No message specified")
	}
	if err := run(*message); err != nil {
		log.Fatalf("ERROR: failed to log: %v\n\t%s", err, *message)
	}
}

func run(message string) error {
	w, err := dialSyslog(Addr, AppName)
	if err != nil {
		return err
	}
	defer w.Close()

	return logMessage(w, message)
}
