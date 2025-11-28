package files

import (
	"fmt"
	"testing"
)

const refOutputTestNewFileWriter string = `hello 0
hello 1
hello 2
hello 3`

func TestNewFileWriter(t *testing.T) {
	path := "output.TestNewFileWriter.txt"
	fw, err := NewFileWriter(path) // to start with a void file
	if err != nil {
		t.Fatal(err)
	}
	defer fw.Close()

	for i := range 4 {
		msg := fmt.Sprintf("hello %d\n", i)
		fw.WriteString(msg)
	}
	fw.Close()

	// Compare content to the reference
	ok, err := FileCompareToString(path, refOutputTestNewFileWriter, true)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Error(err)
	}
}
