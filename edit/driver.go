package edit

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/gboulant/dingo-sys/files"
)

type Driver interface {
	Name() string
	EditCmd(fpath string) (cmd *exec.Cmd, clean func())
}

// -----------------------------------------------------
// Driver implementation for vim (Vi Improved)
type ViDriver struct{}

func (d ViDriver) Name() string {
	return "Vim (Vi Improved)"
}
func (d ViDriver) EditCmd(fpath string) (cmd *exec.Cmd, clean func()) {
	cmd = exec.Command("vi", "-n", fpath) // -n prevents from creating swap files
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout

	// the clean function deletes the swap files, if exists
	clean = func() {
		log.Printf("execute clean function on file: %s\n", fpath)
		dirpath := filepath.Dir(fpath)
		basename := filepath.Base(fpath)
		swapname := fmt.Sprintf(".%s.swp", basename)
		swappath := filepath.Join(dirpath, swapname)
		err := os.Remove(swappath)
		if err != nil && !os.IsNotExist(err) {
			log.Printf("clean function fails du to error: %s\n", err)
		}
	}
	return cmd, clean
}

// -----------------------------------------------------
func TmpFile(text string) (fpath string, err error) {

	f, err := os.CreateTemp("", "text")
	if err != nil {
		return "", err
	}
	defer f.Close()

	_, err = f.WriteString(text)
	if err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}

// -----------------------------------------------------

func EditFile(fpath string, driver Driver) error {
	log.Printf("Edit file %s using editor driver %s\n", fpath, driver.Name())
	cmd, clean := driver.EditCmd(fpath)
	defer clean()
	err := cmd.Run()
	if err != nil {
		return fmt.Errorf("editfile fails du to error: %s", err)
	}
	return nil
}

func EditText(text string) (newtext string, err error) {
	fpath, err := TmpFile(text)
	if err != nil {
		return text, fmt.Errorf("can not create a tmp file du to error: %s", err)
	}
	defer func() {
		log.Printf("removing file %s\n", fpath)
		if rmerr := os.Remove(fpath); rmerr != nil {
			log.Printf("WRN: file %s has not been removed because of error: %s\n", fpath, rmerr)
			if err == nil {
				err = rmerr
			} else {
				err = fmt.Errorf("%s (and %s)", err, rmerr)
			}
		}
	}()

	driver := ViDriver{}
	err = EditFile(fpath, driver)

	// >>>>>> Simulate a cumulative error: when editing and at defer
	//err = fmt.Errorf("editfile %s with driver %s fails", fpath, driver.Name())
	//os.Remove(fpath)
	// >>>>>>

	return files.FileContent(fpath, true)
}
