package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

const exportSheetName = "Timesheet"

// ExportTimesheetExcel writes the given rows (as currently shown in the
// grid) to an .xlsx file for the period between startDate and endDate
// (inclusive, "YYYY-MM-DD"), after prompting the user for a save location.
// Returns the saved file path, or "" if the user cancelled the dialog.
func (a *App) ExportTimesheetExcel(rows []TimesheetRow, startDate, endDate string) (string, error) {
	start, end, err := parseDateRange(startDate, endDate)
	if err != nil {
		return "", err
	}

	var days []time.Time
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		days = append(days, d)
	}

	sorted := make([]TimesheetRow, len(rows))
	copy(sorted, rows)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].IssueKey < sorted[j].IssueKey })

	f := excelize.NewFile()
	defer f.Close()

	if err := f.SetSheetName("Sheet1", exportSheetName); err != nil {
		return "", fmt.Errorf("failed to build spreadsheet: %w", err)
	}

	headerStyle, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}})
	if err != nil {
		return "", fmt.Errorf("failed to build spreadsheet: %w", err)
	}

	headers := []string{"Issue", "Summary"}
	for _, d := range days {
		headers = append(headers, d.Format("Mon 02 Jan"))
	}
	headers = append(headers, "Total")

	for col, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(col+1, 1)
		_ = f.SetCellValue(exportSheetName, cell, header)
	}
	lastColName, _ := excelize.ColumnNumberToName(len(headers))
	_ = f.SetCellStyle(exportSheetName, "A1", lastColName+"1", headerStyle)

	dayTotals := make([]float64, len(days))
	var grandTotal float64

	for rowIdx, row := range sorted {
		excelRow := rowIdx + 2
		issueCell, _ := excelize.CoordinatesToCellName(1, excelRow)
		summaryCell, _ := excelize.CoordinatesToCellName(2, excelRow)
		_ = f.SetCellValue(exportSheetName, issueCell, row.IssueKey)
		_ = f.SetCellValue(exportSheetName, summaryCell, row.Summary)

		var rowTotal float64
		for i, d := range days {
			hours := parseLoggedHours(row.Logs[d.Format("2006-01-02")].Hours)
			rowTotal += hours
			dayTotals[i] += hours
			if hours > 0 {
				cell, _ := excelize.CoordinatesToCellName(3+i, excelRow)
				_ = f.SetCellValue(exportSheetName, cell, hours)
			}
		}
		grandTotal += rowTotal
		totalCell, _ := excelize.CoordinatesToCellName(3+len(days), excelRow)
		_ = f.SetCellValue(exportSheetName, totalCell, rowTotal)
	}

	// Grand-total row summing every tracker, plus a per-day sum.
	totalRow := len(sorted) + 2
	totalLabelCell, _ := excelize.CoordinatesToCellName(1, totalRow)
	_ = f.SetCellValue(exportSheetName, totalLabelCell, "Total")
	for i, dayTotal := range dayTotals {
		if dayTotal > 0 {
			cell, _ := excelize.CoordinatesToCellName(3+i, totalRow)
			_ = f.SetCellValue(exportSheetName, cell, dayTotal)
		}
	}
	grandTotalCell, _ := excelize.CoordinatesToCellName(3+len(days), totalRow)
	_ = f.SetCellValue(exportSheetName, grandTotalCell, grandTotal)

	totalRowStartCell, _ := excelize.CoordinatesToCellName(1, totalRow)
	totalRowEndCell, _ := excelize.CoordinatesToCellName(len(headers), totalRow)
	_ = f.SetCellStyle(exportSheetName, totalRowStartCell, totalRowEndCell, headerStyle)

	_ = f.SetColWidth(exportSheetName, "A", "A", 14)
	_ = f.SetColWidth(exportSheetName, "B", "B", 48)

	defaultName := fmt.Sprintf("jira-punch-timesheet_%s_to_%s.xlsx", startDate, endDate)
	path, err := wailsruntime.SaveFileDialog(a.ctx, wailsruntime.SaveDialogOptions{
		DefaultFilename: defaultName,
		Filters: []wailsruntime.FileFilter{
			{DisplayName: "Excel Workbook (*.xlsx)", Pattern: "*.xlsx"},
		},
	})
	if err != nil {
		return "", fmt.Errorf("failed to open save dialog: %w", err)
	}
	if path == "" {
		return "", nil
	}

	if err := f.SaveAs(path); err != nil {
		return "", fmt.Errorf("failed to save Excel file: %w", err)
	}

	return path, nil
}

func parseLoggedHours(value string) float64 {
	trimmed := strings.TrimSuffix(value, "h")
	hours, err := strconv.ParseFloat(trimmed, 64)
	if err != nil {
		return 0
	}
	return hours
}
