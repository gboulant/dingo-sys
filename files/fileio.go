package files

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// ------------------------------------------------------------------
// Read from file

const TrimCutSet = " \n\r"

// FileContent returns the content of the file as a string (the content
// is supposed to be a readable text). If trim is true then the string
// is trimmed by left and right from unexpected characters space, \n and
// \r.
func FileContent(fpath string, trim bool) (string, error) {
	bytes, err := os.ReadFile(fpath)
	if err != nil {
		return "", err
	}
	s := string(bytes)
	if trim {
		s = strings.Trim(s, TrimCutSet)
	}
	return s, nil
}

// ------------------------------------------------------------------
// Write to files

// FileWriter returns a buffer writer to a given file
type FileWriter struct {
	*bufio.Writer
	file *os.File
	path string
}

func (w FileWriter) Close() error {
	w.Flush()
	w.file.Sync()
	return w.file.Close()
}

const DefaultOpenFlag = os.O_CREATE | os.O_WRONLY | os.O_TRUNC

// NewFileWriter is an execution of NewFileWriterWithFlag with the default flag
func NewFileWriter(fpath string) (*FileWriter, error) {
	return NewFileWriterWithFlag(fpath, DefaultOpenFlag)
}

// NewFileWriterWithFlag open a writer to the output file specified by path. If
// the directory containing this path does not exist, then it tries to create
// it.
func NewFileWriterWithFlag(fpath string, flag int) (*FileWriter, error) {
	err := CheckAndMakeDir(filepath.Dir(fpath))
	if err != nil {
		return nil, err
	}
	file, err := os.OpenFile(fpath, flag, 0600)
	if err != nil {
		return nil, err
	}
	fw := FileWriter{Writer: bufio.NewWriter(file), file: file, path: fpath}
	return &fw, nil
}

// WriteBytes writes the given array of bytes to the specified file content.
//func WriteBytes(fpath string, bytes []byte) error {
