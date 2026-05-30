package exporter

import (
	"fmt"

	"gene-aligner/internal/model"

	"github.com/xuri/excelize/v2"
)

type ExcelExporter struct{}

func NewExcelExporter() *ExcelExporter {
	return &ExcelExporter{}
}

func (e *ExcelExporter) ExportResults(results []model.AlignmentResult, sequences []model.Sequence) (*excelize.File, error) {
	f := excelize.NewFile()
	defer f.Close()

	sheet := "Alignment Results"
	idx, err := f.NewSheet(sheet)
	if err != nil {
		return nil, err
	}
	f.SetActiveSheet(idx)

	headers := []string{"Seq A", "Seq B", "Score", "Identity (%)", "Similarity (%)", "Gap Openings", "Alignment A", "Alignment B"}
	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "FFFFFF", Size: 11},
		Fill:      excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"0F3460"}},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border:    []excelize.Border{{Type: "left", Color: "1A1A2E"}, {Type: "right", Color: "1A1A2E"}, {Type: "top", Color: "1A1A2E"}, {Type: "bottom", Color: "1A1A2E"}},
	})

	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, h)
		f.SetCellStyle(sheet, cell, cell, headerStyle)
	}

	highSimStyle, _ := f.NewStyle(&excelize.Style{
		Fill:   excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"2ECC71"}},
		Font:   &excelize.Font{Bold: true, Color: "000000"},
		Border: []excelize.Border{{Type: "left", Color: "1A1A2E"}, {Type: "right", Color: "1A1A2E"}, {Type: "top", Color: "1A1A2E"}, {Type: "bottom", Color: "1A1A2E"}},
	})

	medSimStyle, _ := f.NewStyle(&excelize.Style{
		Fill:   excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"F39C12"}},
		Font:   &excelize.Font{Color: "000000"},
		Border: []excelize.Border{{Type: "left", Color: "1A1A2E"}, {Type: "right", Color: "1A1A2E"}, {Type: "top", Color: "1A1A2E"}, {Type: "bottom", Color: "1A1A2E"}},
	})

	lowSimStyle, _ := f.NewStyle(&excelize.Style{
		Fill:   excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"E74C3C"}},
		Font:   &excelize.Font{Color: "FFFFFF"},
		Border: []excelize.Border{{Type: "left", Color: "1A1A2E"}, {Type: "right", Color: "1A1A2E"}, {Type: "top", Color: "1A1A2E"}, {Type: "bottom", Color: "1A1A2E"}},
	})

	defaultStyle, _ := f.NewStyle(&excelize.Style{
		Border: []excelize.Border{{Type: "left", Color: "2C3E50"}, {Type: "right", Color: "2C3E50"}, {Type: "top", Color: "2C3E50"}, {Type: "bottom", Color: "2C3E50"}},
	})

	for i, r := range results {
		row := i + 2
		cells := []interface{}{
			r.SeqAName,
			r.SeqBName,
			r.Score,
			r.Identity,
			r.Similarity,
			r.GapOpenings,
			r.AlignmentA,
			r.AlignmentB,
		}
		for j, v := range cells {
			cell, _ := excelize.CoordinatesToCellName(j+1, row)
			f.SetCellValue(sheet, cell, v)
		}

		for j := 0; j < len(headers); j++ {
			cell, _ := excelize.CoordinatesToCellName(j+1, row)
			f.SetCellStyle(sheet, cell, cell, defaultStyle)
		}

		simCell, _ := excelize.CoordinatesToCellName(5, row)
		idCell, _ := excelize.CoordinatesToCellName(4, row)
		if r.Similarity >= 80 {
			f.SetCellStyle(sheet, simCell, simCell, highSimStyle)
			f.SetCellStyle(sheet, idCell, idCell, highSimStyle)
		} else if r.Similarity >= 50 {
			f.SetCellStyle(sheet, simCell, simCell, medSimStyle)
			f.SetCellStyle(sheet, idCell, idCell, medSimStyle)
		} else {
			f.SetCellStyle(sheet, simCell, simCell, lowSimStyle)
			f.SetCellStyle(sheet, idCell, idCell, lowSimStyle)
		}
	}

	colWidths := map[string]float64{"A": 18, "B": 18, "C": 10, "D": 14, "E": 16, "F": 14, "G": 40, "H": 40}
	for col, w := range colWidths {
		f.SetColWidth(sheet, col, col, w)
	}

	return f, nil
}

func (e *ExcelExporter) ExportMatrix(matrix [][]float64, labels []string) (*excelize.File, error) {
	f := excelize.NewFile()
	defer f.Close()

	sheet := "Similarity Matrix"
	idx, err := f.NewSheet(sheet)
	if err != nil {
		return nil, err
	}
	f.SetActiveSheet(idx)

	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "FFFFFF", Size: 10},
		Fill:      excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"0F3460"}},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
		Border:    []excelize.Border{{Type: "left", Color: "1A1A2E"}, {Type: "right", Color: "1A1A2E"}, {Type: "top", Color: "1A1A2E"}, {Type: "bottom", Color: "1A1A2E"}},
	})

	cornerStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "FFFFFF", Size: 10},
		Fill:      excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"1A1A2E"}},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border:    []excelize.Border{{Type: "left", Color: "2C3E50"}, {Type: "right", Color: "2C3E50"}, {Type: "top", Color: "2C3E50"}, {Type: "bottom", Color: "2C3E50"}},
	})

	f.SetCellValue(sheet, "A1", "")
	f.SetCellStyle(sheet, "A1", "A1", cornerStyle)

	for j, label := range labels {
		cell, _ := excelize.CoordinatesToCellName(j+2, 1)
		f.SetCellValue(sheet, cell, label)
		f.SetCellStyle(sheet, cell, cell, headerStyle)
	}

	for i, label := range labels {
		cell, _ := excelize.CoordinatesToCellName(1, i+2)
		f.SetCellValue(sheet, cell, label)
		f.SetCellStyle(sheet, cell, cell, headerStyle)
	}

	highStyle, _ := f.NewStyle(&excelize.Style{
		Fill:      excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"2ECC71"}},
		Font:      &excelize.Font{Bold: true, Color: "000000", Size: 10},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border:    []excelize.Border{{Type: "left", Color: "2C3E50"}, {Type: "right", Color: "2C3E50"}, {Type: "top", Color: "2C3E50"}, {Type: "bottom", Color: "2C3E50"}},
	})

	medHighStyle, _ := f.NewStyle(&excelize.Style{
		Fill:      excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"82E0AA"}},
		Font:      &excelize.Font{Color: "000000", Size: 10},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border:    []excelize.Border{{Type: "left", Color: "2C3E50"}, {Type: "right", Color: "2C3E50"}, {Type: "top", Color: "2C3E50"}, {Type: "bottom", Color: "2C3E50"}},
	})

	medStyle, _ := f.NewStyle(&excelize.Style{
		Fill:      excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"F39C12"}},
		Font:      &excelize.Font{Color: "000000", Size: 10},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border:    []excelize.Border{{Type: "left", Color: "2C3E50"}, {Type: "right", Color: "2C3E50"}, {Type: "top", Color: "2C3E50"}, {Type: "bottom", Color: "2C3E50"}},
	})

	lowStyle, _ := f.NewStyle(&excelize.Style{
		Fill:      excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"E74C3C"}},
		Font:      &excelize.Font{Color: "FFFFFF", Size: 10},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border:    []excelize.Border{{Type: "left", Color: "2C3E50"}, {Type: "right", Color: "2C3E50"}, {Type: "top", Color: "2C3E50"}, {Type: "bottom", Color: "2C3E50"}},
	})

	diagStyle, _ := f.NewStyle(&excelize.Style{
		Fill:      excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"1A1A2E"}},
		Font:      &excelize.Font{Bold: true, Color: "FFFFFF", Size: 10},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border:    []excelize.Border{{Type: "left", Color: "2C3E50"}, {Type: "right", Color: "2C3E50"}, {Type: "top", Color: "2C3E50"}, {Type: "bottom", Color: "2C3E50"}},
	})

	for i, row := range matrix {
		for j, val := range row {
			cell, _ := excelize.CoordinatesToCellName(j+2, i+2)
			f.SetCellValue(sheet, cell, fmt.Sprintf("%.4f", val))

			var style int
			if i == j {
				style = diagStyle
			} else if val >= 0.8 {
				style = highStyle
			} else if val >= 0.6 {
				style = medHighStyle
			} else if val >= 0.4 {
				style = medStyle
			} else {
				style = lowStyle
			}
			f.SetCellStyle(sheet, cell, cell, style)
		}
	}

	n := len(labels)
	w := 14.0
	f.SetColWidth(sheet, "A", "A", 18)
	if n > 0 {
		endCol, _ := excelize.CoordinatesToCellName(n+1, 1)
		f.SetColWidth(sheet, "B", endCol, w)
	}

	legendSheet := "Legend"
	f.NewSheet(legendSheet)
	legendData := []struct {
		Label string
		Color string
	}{
		{"Self-comparison (diagonal)", "1A1A2E"},
		{"High similarity (>=80%)", "2ECC71"},
		{"Medium-high similarity (60-80%)", "82E0AA"},
		{"Medium similarity (40-60%)", "F39C12"},
		{"Low similarity (<40%)", "E74C3C"},
	}
	for i, ld := range legendData {
		cell, _ := excelize.CoordinatesToCellName(1, i+1)
		f.SetCellValue(legendSheet, cell, ld.Label)
		style, _ := f.NewStyle(&excelize.Style{
			Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{ld.Color}},
			Font: &excelize.Font{Bold: true, Color: "FFFFFF"},
		})
		f.SetCellStyle(legendSheet, cell, cell, style)
	}
	f.SetColWidth(legendSheet, "A", "A", 40)

	f.DeleteSheet("Sheet1")

	return f, nil
}
