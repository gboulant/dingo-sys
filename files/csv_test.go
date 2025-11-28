package files

import (
	"encoding/json"
	"log"
	"math"
	"strconv"
	"strings"
	"testing"
)

// ToJSON returns a JSON representation of the object o
func ToJSON(o any, indent bool) string {
	var b []byte
	if indent {
		b, _ = json.MarshalIndent(o, "", "  ")
	} else {
		b, _ = json.Marshal(o)
	}
	return string(b)
}

// String2Float converts the specified string into a float (return NaN if the
// conversion fails).
func String2Float(s string) float64 {
	x, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return math.NaN()
	}
	return x
}
func TestCSVload(t *testing.T) {

	csvpath := "datafiles/sensors.csv"
	dataset, err := CSVload(csvpath)
	if err != nil {
		t.Error(err)
	}
	//logger.Println(dataset)

	// The following shows how to map the rows to a specifc data structure
	type data struct {
		Type string
		Name string
		X    float64
		Y    float64
		Z    float64
	}

	for _, row := range dataset {
		stype := row["Sensor"]
		sname := row["Name"]
		x := row["x (mm)"]
		y := row["y (mm)"]
		z := row["z (mm)"]

		var sensor data
		if stype != "Vibrating wire" {
			sensor = data{
				Type: stype,
				Name: sname,
				X:    String2Float(x),
				Y:    String2Float(y),
				Z:    String2Float(z),
			}
		} else {
			ly := strings.Split(y, "-")
			sensor = data{
				Type: stype,
				Name: sname,
				X:    String2Float(x),
				Y:    String2Float(ly[0]),
				Z:    String2Float(z),
			}
		}

		log.Printf("%v\n", ToJSON(sensor, false))
	}
}
