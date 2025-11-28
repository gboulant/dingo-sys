package main

import (
	"fmt"
	"log"
	"time"

	"github.com/gboulant/dingo-sys/files"
	"github.com/gboulant/dingo-sys/stdout"
)

func main() {
	fmt.Println("demo is starting (you should see this message)")
	if err := demo(); err != nil {
		log.Fatal(err)
	}
	fmt.Println("demo is stopping (you should see this message)")
}

func demo() error {
	reader, err := stdout.NewStdoutReader()
	if err != nil {
		return err
	}
	defer reader.Close()

	// Execute something that print on standard output
	errchan := make(chan error, 1)
	go func() {
		for i := range 10 {
			fmt.Printf("message %d\n", i)
			i++
			time.Sleep(100 * time.Millisecond)
		}
		errchan <- nil
	}()

	// The reader can be used to read data written to stdout. In this
	// example, we read all these data and write them in a file
	outpath := "output.demo02.txt"
	writer, err := files.NewFileWriter(outpath)
	if err != nil {
		return err
	}
	defer writer.Close()

	go func() {
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				errchan <- err
				return
			}
			log.Printf("line read from stdout: %s", line)
			_, err = writer.WriteString(line)
			if err != nil {
				errchan <- err
				return
			}
			writer.Flush()
		}
	}()

	err = <-errchan
	return err
}
