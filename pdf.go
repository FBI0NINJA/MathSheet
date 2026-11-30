package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"math"

	"github.com/go-pdf/fpdf"
)

//go:embed font-regular.ttf
var fontRegular []byte

//go:embed font-bold.ttf
var fontBold []byte

const (
	pageW   = 210.0
	pageH   = 297.0
	marginL = 16.0
	marginR = 16.0
	marginT = 14.0
	marginB = 18.0
)

func questionHeight(topic string) float64 {
	switch topic {
	case "equations":
		return 13
	case "geometry", "gcdlcm":
		return 12
	}
	return 10.5
}

// BuildPDF renders the worksheet as an A4 PDF.
func BuildPDF(s Sheet) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(marginL, marginT, marginR)
	pdf.SetAutoPageBreak(false, 0)
	pdf.AddUTF8FontFromBytes("dj", "", fontRegular)
	pdf.AddUTF8FontFromBytes("dj", "B", fontBold)
	pdf.AliasNbPages("{nb}")
	pdf.SetFooterFunc(func() {
		pdf.SetY(pageH - 12)
		pdf.SetFont("dj", "", 8)
		pdf.SetTextColor(130, 136, 146)
		pdf.CellFormat(120, 5, fmt.Sprintf("MathSheet  ·  %s  ·  set %d", s.Title, s.Seed), "", 0, "L", false, 0, "")
		pdf.CellFormat(pageW-marginL-marginR-120, 5, fmt.Sprintf("page %d of {nb}", pdf.PageNo()), "", 0, "R", false, 0, "")
	})

	pdf.AddPage()
	drawHeader(pdf, s)

	cols := s.Columns
	gap := 8.0
	colW := (pageW - marginL - marginR - gap*float64(cols-1)) / float64(cols)
	per := int(math.Ceil(float64(len(s.Questions)) / float64(cols)))
	yTop := 50.0
	qh := questionHeight(s.Topic)
	if spread := (pageH - marginB - yTop) / float64(per); spread > qh {
		qh = spread
	}
	if qh > 20 {
		qh = 20
	}

	for c := 0; c < cols; c++ {
		x := marginL + float64(c)*(colW+gap)
		y := yTop
		for i := 0; i < per; i++ {
			idx := c*per + i
			if idx >= len(s.Questions) {
				break
			}
			if y+qh > pageH-marginB {
				pdf.AddPage()
				y = marginT + 6
			}
			q := s.Questions[idx]
			pdf.SetXY(x, y)
			pdf.SetFont("dj", "B", 10)
			pdf.SetTextColor(150, 156, 166)
			pdf.CellFormat(8, 6, fmt.Sprintf("%d.", idx+1), "", 0, "L", false, 0, "")
			pdf.SetFont("dj", "", 11.5)
			pdf.SetTextColor(24, 28, 36)
			pdf.SetXY(x+8, y)
			pdf.MultiCell(colW-8, 6, q.Text, "", "L", false)
			y += qh
		}
	}

	if s.ShowKey {
		pdf.AddPage()
		pdf.SetXY(marginL, marginT)
		pdf.SetFont("dj", "B", 18)
		pdf.SetTextColor(24, 28, 36)
		pdf.CellFormat(pageW-marginL-marginR, 9, "Answer Key", "", 1, "C", false, 0, "")
		pdf.SetFont("dj", "", 10)
		pdf.SetTextColor(120, 126, 136)
		pdf.CellFormat(pageW-marginL-marginR, 6, fmt.Sprintf("%s  ·  %s  ·  set %d", s.TopicName, s.LevelName, s.Seed), "", 1, "C", false, 0, "")
		y := pdf.GetY() + 6

		keyCols := 3
		keyGap := 6.0
		keyW := (pageW - marginL - marginR - keyGap*float64(keyCols-1)) / float64(keyCols)
		keyPer := int(math.Ceil(float64(len(s.Questions)) / float64(keyCols)))
		lineH := 8.0
		if spread := (pageH - marginB - y) / float64(keyPer); spread > lineH {
			lineH = spread
		}
		if lineH > 14 {
			lineH = 14
		}
		for c := 0; c < keyCols; c++ {
			x := marginL + float64(c)*(keyW+keyGap)
			cy := y
			for i := 0; i < keyPer; i++ {
				idx := c*keyPer + i
				if idx >= len(s.Questions) {
					break
				}
				if cy+lineH > pageH-marginB {
					pdf.AddPage()
					cy = marginT + 4
				}
				q := s.Questions[idx]
				pdf.SetXY(x, cy)
				pdf.SetFont("dj", "B", 9)
				pdf.SetTextColor(150, 156, 166)
				pdf.CellFormat(8, 6, fmt.Sprintf("%d.", idx+1), "", 0, "L", false, 0, "")
				pdf.SetFont("dj", "", 10)
				pdf.SetTextColor(24, 28, 36)
				pdf.SetXY(x+8, cy)
				pdf.MultiCell(keyW-8, 6, q.Answer, "", "L", false)
				cy += lineH
			}
		}
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func drawHeader(pdf *fpdf.Fpdf, s Sheet) {
	pdf.SetFillColor(47, 109, 246)
	pdf.Rect(marginL, marginT, 26, 3, "F")

	pdf.SetXY(marginL, marginT+7)
	pdf.SetFont("dj", "B", 20)
	pdf.SetTextColor(18, 22, 30)
	pdf.CellFormat(pageW-marginL-marginR, 10, s.Title, "", 1, "L", false, 0, "")

	pdf.SetFont("dj", "", 10)
	pdf.SetTextColor(115, 122, 133)
	pdf.CellFormat(pageW-marginL-marginR, 6, s.Subtitle, "", 1, "L", false, 0, "")

	pdf.Ln(3)
	pdf.SetFont("dj", "", 10)
	pdf.SetTextColor(45, 50, 60)
	pdf.CellFormat(88, 8, "Name: ________________________", "", 0, "L", false, 0, "")
	pdf.CellFormat(58, 8, "Date: ________________", "", 0, "L", false, 0, "")
	pdf.CellFormat(0, 8, "Score: ________", "", 1, "L", false, 0, "")

	y := pdf.GetY() + 2
	pdf.SetDrawColor(212, 216, 224)
	pdf.SetLineWidth(0.3)
	pdf.Line(marginL, y, pageW-marginR, y)
	pdf.SetLineWidth(0.2)
	pdf.SetY(y + 3)
}
