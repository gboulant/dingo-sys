package stdout

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/gboulant/dingo-sys/files"
)

const outputTestNewStdoutHandler string = `message 0
message 1
message 2
message 3
message 4`

func TestNewStdoutHandler(t *testing.T) {
	fmt.Println("test started")

	// 1. Create a line process that write the line in a file
	outpath := "output.TestNewStdoutHandler.txt"
	flag := os.O_CREATE | os.O_WRONLY // to restart from scratch for the test
	fw, err := files.NewFileWriterWithFlag(outpath, flag)
	if err != nil {
		t.Fatal(err)
	}
	defer fw.Close()

	process := func(line string) {
		fw.WriteString(line)
		fw.Flush()
	}

	// 2. Intialise the StdoutHandler that reads the stout and call the
	// process function when a line is received
	handler, err := NewStdoutHandler(process)
	if err != nil {
		t.Fatal(err)
	}
	handler.Start()

	// 3. Execute a go routine that write lines on the standard output
	ended := make(chan bool, 1)
	go func() {
		for i := range 5 {
			fmt.Printf("message %d\n", i)
			i++
			time.Sleep(100 * time.Millisecond)
		}
		ended <- true
	}()

	<-ended
	handler.Stop()

	// 4. Compare the resulting file content to the reference
	fw.Close()
	if ok, err := files.FileCompareToString(outpath, outputTestNewStdoutHandler, true); err != nil || !ok {
		t.Error(err)
	}

	fmt.Println("test finished")
}
