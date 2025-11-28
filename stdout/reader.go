package stdout

import (
	"bufio"
	"os"
)

// stdout keeps a reference toward the original Stdout stream. It must
// be initialize in a init function so that the original reference can
// be assigned. This value can be used to restore the
var stdout *os.File

func init() {
	stdout = os.Stdout
}

// StdoutReader can be used to handle data printed to the standard
// output, and for example to redirect the data toward another stream,
// like a file. The method consists in opening a pipe, i.e. a couple of
// a reader and a writer that are piped to each other (the data written
// to the writer part are piped to the reader and can be read from the
// reader part), the to bind (assign) the writer part to the original
// stdout stream (it is like we replace the stdout by this writer
// stream).
type StdoutReader struct {
	*bufio.Reader
	fr, fw *os.File
}

// StdoutReaderAutoActivate specifies if a new instance of StoutReader
// should be activate at creation (if true) or if it should be
// explicitly activated using the Activate method. The default is true
// (auto activated)
var StdoutReaderAutoActivate bool = true

// NewStdoutReader creates a bufio reader that can read data printed to
// stdout. When created, the reader is operationnal but is not
// activated, i.e. the stdout stream is not redirected to the input of
// the internal pipe. To activate the stdout reader, call the method
// Activate. To unactivate (and restore the original stdout), call
// Deactivate. To definitively terminate the stdout reader, call Close.
func NewStdoutReader() (*StdoutReader, error) {
	fr, fw, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	reader := StdoutReader{Reader: bufio.NewReader(fr), fr: fr, fw: fw}
	if StdoutReaderAutoActivate {
		reader.Activate()
	}
	return &reader, nil
}

// Activate binds the standart output stream to the writer part of the
// internal pipe of this StdoutReader, so that the message printed to
// stdout can be read from the reader part of the pipe (and then using
// this bufio reader).
func (r *StdoutReader) Activate() {
	// Redefine the stdout: mapped to the writer part of the pipe
	os.Stdout = r.fw
}

// Deactivate deactivates the redirection of stdout, and restore it to
// its original value. The pipe is kept alive and the reader can be
// reactivated after a deactivation.
func (r *StdoutReader) Deactivate() {
	// restore the original stdout
	os.Stdout = stdout
}

// Close is like Deactivate but it also close the writer part of the
// pipe. Then the reader can not be activated any more. You should call
// Close only if you are sure to not use the reader any more, otherwize
// call Deactivate. If you don't know what function to call, call
// Deactivate.
func (r *StdoutReader) Close() error {
	r.Deactivate()
	// We only close the writer part because when calling Close, we
	// specify explicitly that we don't want to the stdout stream to be
	// redirct to the pipe. But we don't close the reader part because
	// we can not be sure that a part of the code still read from this
	// reader (even if there will have no more message to read)
	return r.fw.Close()
}
