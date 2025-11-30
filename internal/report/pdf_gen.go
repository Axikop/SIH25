package report

import (
	"fmt"
	"time"
	"sih2025/internal/engine"

	"github.com/jung-kurt/gofpdf"
)

// GenerateReport creates a PDF file from the audit results
func GenerateReport(results []engine.AuditResult) (string, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	
	// 1. Header (Professional Look)
	pdf.SetFont("Arial", "B", 16)
	pdf.Cell(40, 10, "NTRO COMPLIANCE AUDIT REPORT")
	pdf.Ln(12)
	
	pdf.SetFont("Arial", "", 10)
	pdf.Cell(40, 10, fmt.Sprintf("Generated on: %s", time.Now().Format(time.RFC1123)))
	pdf.Ln(6)
	pdf.Cell(40, 10, "Target System: WINDOWS WORKSTATION (SIH-DEMO)")
	pdf.Ln(15)

	// 2. Summary Stats
	pass := 0
	fail := 0
	for _, r := range results {
		if r.Status == "FAIL" {
			fail++
		} else {
			pass++
		}
	}
	
	// Draw a simple Score Box
	pdf.SetFillColor(240, 240, 240)
	pdf.Rect(10, 35, 190, 20, "F")
	pdf.SetXY(12, 38)
	pdf.SetFont("Arial", "B", 12)
	// Calculate percentage
    total := pass + fail
    percent := 0
    if total > 0 {
        // Add 0.5 to cast float to nearest int (Standard Rounding)
        percent = int((float64(pass)/float64(total)*100) + 0.5)
    }

    // ... inside the PDF drawing ...
    pdf.Cell(40, 10, fmt.Sprintf("Compliance Score: %d%%", percent))
	pdf.SetX(100)
	pdf.SetTextColor(0, 128, 0)
	pdf.Cell(40, 10, fmt.Sprintf("PASSED: %d", pass))
	pdf.SetX(150)
	pdf.SetTextColor(255, 0, 0)
	pdf.Cell(40, 10, fmt.Sprintf("FAILED: %d", fail))
	pdf.SetTextColor(0, 0, 0) // Reset color
	pdf.Ln(25)

	// 3. The Table Header
	pdf.SetFont("Arial", "B", 10)
	pdf.SetFillColor(200, 200, 200)
	pdf.CellFormat(30, 10, "ID", "1", 0, "", true, 0, "")
	pdf.CellFormat(110, 10, "RULE DESCRIPTION", "1", 0, "", true, 0, "")
	pdf.CellFormat(25, 10, "SEVERITY", "1", 0, "", true, 0, "")
	pdf.CellFormat(25, 10, "STATUS", "1", 1, "", true, 0, "")

	// 4. The Table Rows
	pdf.SetFont("Arial", "", 9)
	for _, item := range results {
		// Colorize Status
		if item.Status == "FAIL" {
			pdf.SetTextColor(255, 0, 0)
		} else {
			pdf.SetTextColor(0, 128, 0)
		}

		pdf.CellFormat(30, 10, item.ID, "1", 0, "", false, 0, "")
		
		// Reset for Name
		pdf.SetTextColor(0, 0, 0)
		pdf.CellFormat(110, 10, item.Name, "1", 0, "", false, 0, "")
		
		pdf.CellFormat(25, 10, item.Severity, "1", 0, "", false, 0, "")
		
		// Status Column
		if item.Status == "FAIL" {
			pdf.SetTextColor(255, 0, 0)
			pdf.SetFont("Arial", "B", 9)
			pdf.CellFormat(25, 10, "FAIL", "1", 1, "C", false, 0, "")
		} else {
			pdf.SetTextColor(0, 128, 0)
			pdf.SetFont("Arial", "B", 9)
			pdf.CellFormat(25, 10, "PASS", "1", 1, "C", false, 0, "")
		}
		
		// Reset Font
		pdf.SetFont("Arial", "", 9)
		pdf.SetTextColor(0, 0, 0)
	}

	// 5. Save File
	filename := "audit_report.pdf"
	err := pdf.OutputFileAndClose(filename)
	return filename, err
}