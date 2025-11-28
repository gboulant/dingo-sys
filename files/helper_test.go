package files

import (
	"log"
	"os"
	"path/filepath"
	"testing"
)

const outputdir = "output.test.d"

var filesWorkingDir = filepath.Join(outputdir, "files")

func init() {
	err := os.MkdirAll(filesWorkingDir, os.ModePerm)
	if err != nil {
		panic(err)
	}

	// Create a set of dummy files for test purpose
	filelist := []string{
		"file01.csv",
		"file02.csv",
		"file03.csv",
		"file01.json",
		"file02.json",
	}
	for _, filename := range filelist {
		_, err = os.Create(filepath.Join(filesWorkingDir, filename))
		if err != nil {
			panic(err)
		}
	}
}

func TestListFilenames(t *testing.T) {

	dirpath := filesWorkingDir

	listfiles, err := ListFilenamesWithFilter(dirpath, FilesCSVFilter)
	if err != nil {
		t.Error(err)
	}
	lenres := len(listfiles)
	lenref := 3
	if lenres != lenref {
		t.Errorf("Found %d files (should have found %d)", lenres, lenref)
	}

	listfiles, err = ListFilenamesWithFilter(dirpath, FilesJSONFilter)
	if err != nil {
		t.Error(err)
	}
	lenres = len(listfiles)
	lenref = 2
	if lenres != lenref {
		t.Errorf("Found %d files (should have found %d)", lenres, lenref)
	}

	listfiles, err = ListFilenames(dirpath)
	if err != nil {
		t.Error(err)
	}
	lenres = len(listfiles)
	lenref = 5
	if lenres != lenref {
		t.Errorf("Found %d files (should have found %d)", lenres, lenref)
	}

	dirpath = filepath.Join(filesWorkingDir, "nonexistingdir")
	_, err = ListFilenames(dirpath)
	if err == nil {
		t.Errorf("Should raise an error, the directory does not exists")
	}
	log.Printf("OK! receive the error: %s\n", err)
}

func TestPathExists(t *testing.T) {

	csvpath := filepath.Join(filesWorkingDir, "file02.csv")
	exists, err := PathExists(csvpath)
	if err != nil {
		t.Error(err)
	}
	if !exists {
		t.Errorf("The file %s exists! Result should be true", csvpath)
	}

	csvpath = filepath.Join(filesWorkingDir, "nonexistingfile.csv")
	exists, err = PathExists(csvpath)
	if err == nil {
		t.Errorf("Should have raise an error. The file %s does not exist", csvpath)
	}
	if exists {
		t.Errorf("The file %s exists! Result should be true", csvpath)
	}
}
