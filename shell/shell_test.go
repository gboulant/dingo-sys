package shell

import (
	"fmt"
	"testing"
	"time"
)

func TestProgressBar(t *testing.T) {
	total := 60
	start := 0
	bar := NewProgressBar(int64(total))
	for i := start; i <= total; i++ {
		bar.Update(int64(i))
		time.Sleep(50 * time.Millisecond)
	}
	bar.Finish()

}

func TestWget(t *testing.T) {
	// Téléchargement du plan des lignes de métro parisien
	urlpath := "https://www.ratp.fr/sites/default/files/plans-lignes/Secteurs/metro%20paris%20avec%20rues.1736943380.pdf"
	path, err := Wget(urlpath, "/tmp")
	if err != nil {
		t.Fatal(err)
	}
	fmt.Printf("File downloaded and available at path: %s\n", path)
}

func TestUnzip(t *testing.T) {
	fpaths, err := Unzip("testfiles/data.zip", "/tmp/datazip")
	if err != nil {
		panic(err)
	}
	fmt.Printf("%s\n", fpaths)
}
