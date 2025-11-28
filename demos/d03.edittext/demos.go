package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gboulant/dingo-sys/edit"
)

var text string = `Une ligne 1 avec un message
Une ligne 2 avec un message
Une ligne 3 avec un message
`

func demo01() {

	fpath, err := edit.TmpFile(text)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		log.Printf("removing file %s\n", fpath)
		err := os.Remove(fpath)
		if err != nil {
			log.Printf("WRN: file %s has not been removed because of error: %s\n", fpath, err)
		}
	}()

	driver := edit.ViDriver{}
	err = edit.EditFile(fpath, driver)
	if err != nil {
		log.Printf("shell_demo01 ends with error: %s\n", err)
	}

}

func demo02() {

	newtext, err := edit.EditText(text)
	if err != nil {
		log.Printf("shell_demo02 ends with error: %s\n", err)
	}
	fmt.Print(newtext)

}
