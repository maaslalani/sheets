package sheets

import (
	"encoding/csv"
	"io"
	"strings"
)

func (m *model) delimiterForPath(path string) rune {
	if m.delimiter != 0 {
		return m.delimiter
	}
	if strings.HasSuffix(strings.ToLower(path), ".tsv") {
		return '\t'
	}
	return ','
}

func (m *model) newDelimitedReader(path string, reader io.Reader) *csv.Reader {
	csvReader := csv.NewReader(reader)
	csvReader.FieldsPerRecord = -1
	csvReader.Comma = m.delimiterForPath(path)
	return csvReader
}

func (m *model) newDelimitedWriter(path string, writer io.Writer) *csv.Writer {
	csvWriter := csv.NewWriter(writer)
	csvWriter.Comma = m.delimiterForPath(path)
	return csvWriter
}
