package logger

import (
	"io"
	"log"
	"os"
)

// New returns a standard logger prefixed for the app.
func New(prefix string) *log.Logger {
	return log.New(os.Stdout, prefix+" ", log.LstdFlags|log.Lshortfile)
}

// NewWithWriter allows tests to capture log output.
func NewWithWriter(prefix string, w io.Writer) *log.Logger {
	return log.New(w, prefix+" ", log.LstdFlags|log.Lshortfile)
}
