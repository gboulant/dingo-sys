package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/gboulant/dingo-sys/shell"
)

func test01homedir() {
	homedir, err := os.UserHomeDir()
	if err != nil {
		panic(err)
	}
	fmt.Printf("Home directory: %s\n", homedir)
}

func test02listing() {
	// In this example, the output is directed on several streams
	// (writers), in particular the standard output, so that we can see
	// in the console output the progress of the execution. The output
	// is also collected in a bytes buffer for postprocess analysis.
	cmd := exec.Command("ls", "-lah")
	if runtime.GOOS == "windows" {
		cmd = exec.Command("tasklist")
	}

	var stdoutBuf, stderrBuf bytes.Buffer
	cmd.Stdout = io.MultiWriter(os.Stdout, &stdoutBuf)
	cmd.Stderr = io.MultiWriter(os.Stderr, &stderrBuf)

	fmt.Println("Starting command ...")
	err := cmd.Run()
	if err != nil {
		log.Fatalf("cmd.Run() failed with %s\n", err)
	}
	fmt.Println("Command ended")
	outStr, errStr := stdoutBuf.String(), stderrBuf.String()
	fmt.Printf("\nout:\n%s\nerr:\n%s\n", outStr, errStr)

}

func test03progressbar() {
	total := 60
	start := 0
	bar := shell.NewProgressBar(int64(total))
	for i := start; i <= total; i++ {
		bar.Update(int64(i))
		time.Sleep(50 * time.Millisecond)
	}
	bar.Finish()
}

func test06wgetAndUnzip() {
	homedir, err := os.UserHomeDir()
	if err != nil {
		panic(err)
	}
	dirpath := filepath.Join(homedir, "testdir")
	fmt.Println("Downloading archive ...")
	urlpath := "https://s3.amazonaws.com/ifcopenshell-builds/ifcopenshell-python-31-v0.7.0-1b1fd1e-linux64.zip"
	zippath, err := shell.Wget(urlpath, dirpath)
	if err != nil {
		panic(err)
	}
	fmt.Printf("File downloaded and available at path: %s\n", zippath)

	fpaths, err := shell.Unzip(zippath, dirpath)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%s\n", fpaths)
}

func main() {
	test01homedir()
	test02listing()
	test03progressbar()
	test06wgetAndUnzip()
}
