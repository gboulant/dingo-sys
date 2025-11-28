package files

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"strings"
)

// FileWriter returns a buffer writer to a given file
type FileWriter struct {
	*bufio.Writer
	file *os.File
	path string
}

func (w FileWriter) Close() error {
	w.Flush()
	return w.file.Close()
}

func NewFileWriter(path string) (*FileWriter, error) {
	flag := os.O_CREATE | os.O_WRONLY | os.O_APPEND
	return NewFileWriterWithFlag(path, flag)
}

func NewFileWriterWithFlag(path string, flag int) (*FileWriter, error) {
	file, err := os.OpenFile(path, flag, 0600)
	if err != nil {
		return nil, err
	}
	fw := FileWriter{Writer: bufio.NewWriter(file), file: file, path: path}
	return &fw, nil
}

// -------------------------------------------------------------------
// Helper tools for handling files

const TrimCutSet = " \n\r"

// FileContent returns the content of the file as a string (the content
// is supposed to be a readable text). If trim is true then the string
// is trimmed by left and right from unexpected characters space, \n and
// \r.
func FileContent(fpath string, trim bool) (string, error) {
	f, err := os.ReadFile(fpath)
	if err != nil {
		return "", err
	}
	s := string(f)
	if trim {
		s = strings.Trim(s, TrimCutSet)
	}
	return s, nil
}

// FileCompare return true if the files have the same content (byte to
// byte), fase otherwize with an error indicating the duifferences
func FileCompare(fpath1, fpath2 string) (bool, error) {
	f1, err := os.ReadFile(fpath1)
	if err != nil {
		return false, err
	}

	f2, err := os.ReadFile(fpath2)
	if err != nil {
		return false, err
	}

	return bytes.Equal(f1, f2), nil
}

func FileCompareToString(fpath, str string, trim bool) (bool, error) {
	content, err := FileContent(fpath, trim)
	if err != nil {
		return false, err
	}
	if trim {
		str = strings.Trim(str, TrimCutSet)
	}
	if content != str {
		return false, fmt.Errorf("the file content is different from reference string")
	}
	return true, nil
}
