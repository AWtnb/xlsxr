package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/xuri/excelize/v2"
)

func readExcel(src string, sep rune, sheetIndex int) error {
	f, err := excelize.OpenFile(src)
	if err != nil {
		return err
	}
	defer func() error {
		return f.Close()
	}()

	sn := f.GetSheetName(sheetIndex)
	rows, err := f.GetRows(sn)
	if err != nil {
		return err
	}

	writer := csv.NewWriter(os.Stdout)
	writer.Comma = sep

	for _, row := range rows {
		if err := writer.Write(row); err != nil {
			return err
		}
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return err
	}

	return nil
}

func checkPath(s string) bool {
	if !strings.HasSuffix(s, ".xlsx") {
		return false
	}
	fs, err := os.Stat(s)
	return err == nil && !fs.IsDir()
}

func run(src string, sheetIndex int) int {
	if !checkPath(src) {
		fmt.Println("invalid path:", src)
		return 1
	}

	err := readExcel(src, '\t', sheetIndex)
	if err != nil {
		fmt.Println(err)
		return 1
	}
	return 0
}

func main() {
	var (
		src   string
		sheet int
	)
	flag.StringVar(&src, "src", "", "source file")
	flag.IntVar(&sheet, "sheet", 0, "sheet index starting from 0")
	flag.Parse()

	os.Exit(run(src, sheet))
}
