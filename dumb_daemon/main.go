package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/peteretelej/tools/internal/env"
)

func main() {
	var (
		logFile = flag.String("logfile", "log.log", "log file to write")
		timeout = flag.Duration("timeout", time.Hour, "timeout after which daemon stops")
		envFile = flag.String("env-file", ".env", "Environment file to load")
	)
	flag.Parse()

	if _, err := os.Stat(*envFile); err == nil {
		if err := env.Load(*envFile); err != nil {
			log.Fatal("Error loading .env file:", err)
		}
	}

	f, err := os.OpenFile(*logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	t := time.Now()

	s := fmt.Sprintf("\n==== RESTARTED (%s) ====\n", time.Now().Format(time.RFC850))
	f.WriteString(s)

	for i := 1; ; i++ {
		time.Sleep(time.Second * 10)

		s := " ping "
		if i%10 == 0 {
			s += "\n"
		}

		if _, err := f.WriteString(s); err != nil {
			log.Fatal(err)
		}

		if time.Now().Sub(t) > *timeout {
			log.Printf("Timeout reached %s", *timeout)
			break
		}
	}
}
