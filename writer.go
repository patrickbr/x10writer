package x10writer

import (
	"fmt"
	"bufio"
	"os"
	"strconv"
	"errors"
	"golang.org/x/text/encoding/charmap"
	"strings"
)

type X10Writer struct {
	file *os.File
	writer *bufio.Writer

	tblName string
	numLines int
	numRecs int

	colLengths []int

	curCol int
}

func (p *X10Writer) OpenTable(path string, table string, colNames []string , colTypes []string ,colLengths []int ) error {
	var e error
	p.file, e = os.Create(path)

	if e != nil {
		return e
	}

	p.curCol = 0

	p.writer = bufio.NewWriter(p.file)

	p.tblName = table
	p.numLines = 0
	p.numRecs = 0

	p.meta("mod")
	p.RawNA("YYYY/MM/DD")
	p.RawNA("HH:MM:SS")
	p.RawNA("aligned")

	p.meta("src")
	p.StringNA("GTFS.de gtfs2vdv 0.1")
	p.StringNA("2024/02/14")
	p.StringNA("19:04:22")

	p.meta("chs")
	p.StringNA("ISO-8859-1")

	p.meta("ver")
	p.StringNA("0.1")

	p.meta("ifv")
	p.StringNA("Version 5.0")

	p.meta("dve")
	p.StringNA("Konvertierung GTFS auf das OEPNV Datenmodell 5.0")

	p.meta("com")
	p.StringNA("Produziert von GTFS.de")
	p.StringNA("Patrick Brosi")

	p.meta("fft")
	p.StringNA("LIO")

	p.meta("  ")

	p.meta("tbl")
	p.RawNA(table)

	p.meta("atr")
	for _, colName := range colNames {
		p.RawNA(colName)
	}

	p.colLengths = make([]int, len(colLengths))
	copy(p.colLengths, colLengths)

	if len(colTypes) != len(colLengths) || len(colNames) != len(colTypes) {
		panic(errors.New("Incorrect cols for table " + table))
	}

	p.meta("frm")
	for i, t := range colTypes {
		if t == "num" {
			p.RawNA(t + "[" + strconv.Itoa(colLengths[i]) + ".0]")
		}
		if t == "char" {
			p.RawNA(t + "[" + strconv.Itoa(colLengths[i]) + "]")
		}
	}

	return nil
}

func (p *X10Writer) CloseTable() error {
	p.meta("end")
	p.IntNA(p.numRecs)
	p.meta("  ")
	p.meta("eof")
	p.IntNA(1)
	p.Flush()

	p.tblName = ""
	p.numLines = 0
	p.numRecs = 0

	return nil
}

func (p *X10Writer) Flush() {
	fmt.Fprintf(p.writer, "\r\n")
	p.writer.Flush()
}

func (p *X10Writer) Row() error {
	if p.numLines == 0 {
		fmt.Fprintf(p.writer, "rec")
	} else {
		fmt.Fprintf(p.writer, "\r\nrec")
	}
	p.numLines += 1
	p.numRecs += 1
	p.curCol = 0
	return nil
}

func (p *X10Writer) meta(t string) error {
	if p.numLines == 0 {
		fmt.Fprintf(p.writer, "%s", t)
	} else {
		fmt.Fprintf(p.writer, "\r\n%s", t)
	}
	p.numLines += 1
	return nil
}

func (p *X10Writer) StringNA(val string) error {
     val = strings.Replace(val, "\"", "\"\"", -1)
	 val = "\"" + val + "\""

	 encoder := charmap.ISO8859_1.NewEncoder()
     enc, err := encoder.Bytes([]byte(val))

     if err != nil {
		 fmt.Println(val)
         panic(err)
     }

	fmt.Fprintf(p.writer, "; %s", enc)
	return nil
}

func (p *X10Writer) IntNA(val int) error {
	fmt.Fprintf(p.writer, "; %d", val)
	return nil
}

func (p *X10Writer) RawNA(val string) error {
	fmt.Fprintf(p.writer, "; %s", val)
	return nil
}

func (p *X10Writer) BoolNA(val bool) error {
	if val {
		fmt.Fprintf(p.writer, "; %d", "1")
	} else {
		fmt.Fprintf(p.writer, "; %d", "0")
	}
	return nil
}

func (p *X10Writer) String(val string) error {
     val = strings.Replace(val, "\"", "\"\"", -1)
	 val = "\"" + val + "\""

	 encoder := charmap.ISO8859_1.NewEncoder()
     enc, err := encoder.Bytes([]byte(val))

     if err != nil {
		 fmt.Println(val)
         panic(err)
     }

	if len(enc) > p.colLengths[p.curCol] + 2{
		panic(errors.New("Value '" + val + "' too long for field"))
	}

	l := strconv.Itoa(p.colLengths[p.curCol] + 2)

	fmt.Fprintf(p.writer, "; %" + l + "s", enc)
	p.curCol += 1
	return nil
}

func (p *X10Writer) Int(val int) error {
	d := strconv.Itoa(val)

	if len(d) > p.colLengths[p.curCol] {
		panic(errors.New("Value '" + d + "' too long for field"))
	}

	l := strconv.Itoa(p.colLengths[p.curCol])

	fmt.Fprintf(p.writer, "; %" + l + "s", d)
	p.curCol += 1
	return nil
}

func (p *X10Writer) Raw(val string) error {
	l := strconv.Itoa(p.colLengths[p.curCol])

	fmt.Fprintf(p.writer, "; %" + l + "s", val)
	p.curCol += 1
	return nil
}

func (p *X10Writer) Bool(val bool) error {
	l := strconv.Itoa(p.colLengths[p.curCol])

	if val {
		fmt.Fprintf(p.writer, "; %" + l + "s", "1")
	} else {
		fmt.Fprintf(p.writer, "; %" + l + "s", "0")
	}
	p.curCol += 1
	return nil
}
