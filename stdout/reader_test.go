package stdout

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gboulant/dingo-sys/files"
)

const outputTestNewStdoutReader string = `message 0
message 1
message 2
message 3
message 4`

func TestNewStdoutReader(t *testing.T) {
	fmt.Println("starting test (this message should be visible on standard output)")

	reader, err := NewStdoutReader()
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()

	// This first go function is to emulate a asynchron process that
	// print to the standard output. At the end, it sends true in the
	// ended channel
	ended := make(chan bool, 1)
	go func() {
		for i := range 5 {
			fmt.Printf("message %d\n", i)
			i++
			time.Sleep(100 * time.Millisecond)
		}
		ended <- true
	}()

	// The reader can be used to read data written to stdout. In this
	// example, we read all these data and write them in a file
	outpath := "output.TestNewStdoutReader.txt"
	outflag := os.O_CREATE | os.O_WRONLY // to start with a void file
	outfile, err := os.OpenFile(outpath, outflag, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer outfile.Close()
	writer := bufio.NewWriter(outfile)

	// This second go routine is a neverending process that read the
	// reader part of the StdoutReader pipe and save the read line into
	// the file. The loop stops when terminated is set to true (when the
	// end has been send into the ended channel, see below)
	terminated := false
	go func() {
		for !terminated {
			line, err := reader.ReadString('\n')
			if err != nil {
				log.Printf("no more line to read from stdout: %s", err)
			} else {
				//log.Printf("line read from stdout: %s", line)
				_, err = writer.WriteString(line)
				if err != nil {
					t.Error(err)
				}
				writer.Flush()
			}
		}
	}()

	terminated = <-ended

	// In this last instruction, we call explicitly the close function
	// of the reader (even if it is a defer call) so that we can see on
	// the standard output the last message printed
	reader.Close()

	// Close the output file and check its content
	writer.Flush()
	outfile.Close()
	if ok, err := files.FileCompareToString(outpath, outputTestNewStdoutReader, true); err != nil || !ok {
		t.Error(err)
	}

	fmt.Println("test finished (this message should be visible on standard output)")
}

const outputTestStdoutReaderActivation string = `This message 02 should NOT be visible on standard output
This message 03 should be visible on standard output
last message`

func TestStdoutReaderActivation(t *testing.T) {
	fmt.Println("starting test (this message 00 should be visible on standard output)")

	StdoutReaderAutoActivate = false
	defer func() { StdoutReaderAutoActivate = true }()

	reader, err := NewStdoutReader()
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()

	outpath := "output.TestStdoutReaderActivation.txt"
	flag := os.O_CREATE | os.O_WRONLY // to restart from scratch for the test
	fw, err := files.NewFileWriterWithFlag(outpath, flag)
	if err != nil {
		t.Fatal(err)
	}
	defer fw.Close()

	lastmessage := "last message"
	ended := make(chan bool, 1)
	go func() {
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				log.Printf("no line to read: %s", err)
			}
			fw.WriteString(line)
			fw.Flush()
			if strings.TrimSuffix(line, "\n") == lastmessage {
				ended <- true
				break
			}
		}
	}()

	fmt.Println("This message 01 should be visible on standard output")
	reader.Activate()
	fmt.Println("This message 02 should NOT be visible on standard output")
	reader.Deactivate()
	fmt.Println("This message 03 should be visible on standard output")
	reader.Activate()
	fmt.Println("This message 03 should be visible on standard output")
	fmt.Println(lastmessage) // this will trigger the end of the never ended reading loop

	<-ended
	reader.Deactivate()

	// Close the output file and check its content
	fw.Close()
	if ok, err := files.FileCompareToString(outpath, outputTestStdoutReaderActivation, true); err != nil || !ok {
		t.Error(err)
	}

	fmt.Println("ending test (this message should be visible on standard output)")
}
