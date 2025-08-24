//go:build windows

package main

import (
	"fmt"
	"net"
)

type windowsWriter struct {
	conn net.Conn
	tag  string
}

func (w *windowsWriter) Err(message string) error {
	return w.write("ERROR", message)
}

func (w *windowsWriter) Warning(message string) error {
	return w.write("WARNING", message)
}

func (w *windowsWriter) Info(message string) error {
	return w.write("INFO", message)
}

func (w *windowsWriter) write(level, message string) error {
	_, err := fmt.Fprintf(w.conn, "<%d>%s %s: %s\n", 3, w.tag, level, message)
	return err
}

func (w *windowsWriter) Close() error {
	return w.conn.Close()
}

func dialSyslog(addr, appname string) (*windowsWriter, error) {
	conn, err := net.Dial("udp", addr)
	if err != nil {
		return nil, fmt.Errorf("failed to dial syslog: %s", addr)
	}
	return &windowsWriter{conn: conn, tag: appname}, nil
}

func logMessage(w *windowsWriter, message string) error {
	switch {
	case *isError:
		return w.Err(message)
	case *isWarning:
		return w.Warning(message)
	default:
		return w.Info(message)
	}
}