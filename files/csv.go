package files

import (
	"encoding/csv"
	"io"
	"os"
)

type CSVDataSet []map[string]string

// CSVread reads this CSV stream and returns a list of maps corresponding for each
// row to a map whose keys are the column names and values the column values.
func CSVread(reader io.Reader) (CSVDataSet, error) {
	csvreader := csv.NewReader(reader)
	csvreader.Comma = ';'
	csvreader.Comment = '#'

	var dataset CSVDataSet

	header, err := csvreader.Read()
	if err != nil {
		return dataset, err
	}
	records, err := csvreader.ReadAll()
	if err != nil {
		return dataset, err
	}
	dataset = make([]map[string]string, len(records))
	for irecord, record := range records {
		datarow := make(map[string]string, len(header))
		for idata := range header {
			datarow[header[idata]] = record[idata]
		}
		dataset[irecord] = datarow
	}
	return dataset, nil
}

// CSVload loads the data from this CSV file. The data are return as a list of
// maps corresponding for each row to a map whose keys are the column names and
// values the column values.
func CSVload(csvpath string) (CSVDataSet, error) {
	csvfile, err := os.Open(csvpath)
	if err != nil {
		return nil, err
	}
	defer csvfile.Close()

	dataset, err := CSVread(csvfile)
	if err != nil {
		return nil, err
	}
	return dataset, nil
}
