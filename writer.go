package x10writer

import (
	"fmt"
	"bufio"
	"os"
	"strconv"
	// "strings"
)

type X10Writer struct {
	file *os.File
	writer *bufio.Writer

	tblName string
	numLines int
	numRecs int
	cols    map[string]int
}

func (p *X10Writer) OpenTable(path string, table string, colNames []string , colTypes []string ,colLengths []int ) error {
	var e error
	p.file, e = os.Create(path)

	if e != nil {
		return e
	}

	p.writer = bufio.NewWriter(p.file)

	p.tblName = table
	p.numLines = 0
	p.numRecs = 0

	p.meta("mod")
	p.Raw("YYYY/MM/DD")
	p.Raw("HH:MM:SS")
	p.Raw("aligned")

	p.meta("chs")
	p.String("ISO-8859-1")

	p.meta("fft")
	p.String("LIO")

	p.meta("  ")

	p.meta("tbl")
	p.Raw(table)

	p.meta("atr")
	for _, colName := range colNames {
		p.Raw(colName)
	}

	p.meta("frm")
	for i, t := range colTypes {
		p.Raw(t + "[" + strconv.Itoa(colLengths[i]) + "]")
	}

	return nil
}

func (p *X10Writer) CloseTable() error {
	p.meta("end")
	p.Int(p.numRecs)
	p.meta("  ")
	p.meta("eof")
	p.Int(1)
	p.writer.Flush()

	p.tblName = ""
	p.numLines = 0
	p.numRecs = 0

	return nil
}

func (p *X10Writer) Flush() {
	p.writer.Flush()
}

func (p *X10Writer) Row() error {
	if p.numLines == 0 {
		fmt.Fprintf(p.writer, "rec")
	} else {
		fmt.Fprintf(p.writer, "\nrec")
	}
	p.numLines += 1
	p.numRecs += 1
	return nil
}

func (p *X10Writer) meta(t string) error {
	if p.numLines == 0 {
		fmt.Fprintf(p.writer, "%s", t)
	} else {
		fmt.Fprintf(p.writer, "\n%s", t)
	}
	p.numLines += 1
	return nil
}

func (p *X10Writer) String(val string) error {
	fmt.Fprintf(p.writer, "; \"%s\"", val)
	return nil
}

func (p *X10Writer) Int(val int) error {
	fmt.Fprintf(p.writer, "; %d", val)
	return nil
}

func (p *X10Writer) Raw(val string) error {
	fmt.Fprintf(p.writer, "; %s", val)
	return nil
}

func (p *X10Writer) Bool(val bool) error {
	if val {
		fmt.Fprint(p.writer, "; 1")
	} else {
		fmt.Fprint(p.writer, "; 0")
	}
	return nil
}
