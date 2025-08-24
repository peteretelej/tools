//go:build !windows

package main

import (
	"log/syslog"
)

func dialSyslog(addr, appname string) (*syslog.Writer, error) {
	return syslog.Dial("udp", addr, syslog.LOG_EMERG|syslog.LOG_KERN, appname)
}

func logMessage(w *syslog.Writer, message string) error {
	switch {
	case *isError:
		return w.Err(message)
	case *isWarning:
		return w.Warning(message)
	default:
		return w.Info(message)
	}
}