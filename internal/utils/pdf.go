package utils

import (
	"bytes"
	"fmt"
	"time"

	"github.com/phpdave11/gofpdf"
	"gitlab.com/baglan-s/test-demo/internal/dto"
)

type Generator struct{}

func NewGenerator() *Generator { return &Generator{} }

func (g *Generator) GenerateStudentReport(s *dto.Student) ([]byte, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	pdf.SetFont("Arial", "B", 16)

	pdf.CellFormat(0, 10, "Student Report", "", 1, "C", false, 0, "")
	pdf.Ln(4)

	pdf.SetFont("Arial", "", 12)
	pdf.CellFormat(40, 7, "Generated:", "", 0, "", false, 0, "")
	pdf.CellFormat(0, 7, time.Now().Format(time.RFC1123), "", 1, "", false, 0, "")

	pdf.Ln(6)

	pdf.SetFont("Arial", "B", 12)
	pdf.CellFormat(40, 7, "ID:", "", 0, "", false, 0, "")
	pdf.SetFont("Arial", "", 12)
	pdf.CellFormat(0, 7, fmt.Sprintf("%d", s.ID), "", 1, "", false, 0, "")

	pdf.SetFont("Arial", "B", 12)
	pdf.CellFormat(40, 7, "Name:", "", 0, "", false, 0, "")
	pdf.SetFont("Arial", "", 12)
	pdf.CellFormat(0, 7, fmt.Sprintf("%s %s", s.FirstName, s.LastName), "", 1, "", false, 0, "")

	pdf.SetFont("Arial", "B", 12)
	pdf.CellFormat(40, 7, "Email:", "", 0, "", false, 0, "")
	pdf.SetFont("Arial", "", 12)
	pdf.CellFormat(0, 7, s.Email, "", 1, "", false, 0, "")

	pdf.SetFont("Arial", "B", 12)
	pdf.CellFormat(40, 7, "Class:", "", 0, "", false, 0, "")
	pdf.SetFont("Arial", "", 12)
	pdf.CellFormat(0, 7, s.Class, "", 1, "", false, 0, "")

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
