// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package docsite

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"hash/adler32"
	"hash/crc32"
	"os"
	"path/filepath"
	"strings"
)

// Samples returns the sample files of the documentation by name: the
// files its examples read, which a reader can download from the site.
// They are written here, so that no document of somebody else is in the
// repository, and are the same bytes on every run.
func Samples() map[string][]byte {
	docx, xlsx := reportDocx(), visitorsXlsx()
	return map[string][]byte{
		"report.docx":   docx,
		"report.pdf":    reportPDF(),
		"visitors.xlsx": xlsx,
		"message.eml":   messageEml(xlsx),
		"notice.html":   []byte(noticeHTML),
	}
}

// WriteSamples writes the sample files to dir, which it makes.
func WriteSamples(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for name, b := range Samples() {
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// A member is one file of a zip package.
type member struct{ name, data string }

// pack makes a zip of the members, in order, with no times in it. They are
// stored, not compressed: what the compressor gives differs from one version
// of Go to the next, and the pages show sizes and places.
func pack(members ...member) []byte {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for _, m := range members {
		w, err := z.CreateHeader(&zip.FileHeader{Name: m.name, Method: zip.Store})
		if err == nil {
			_, err = w.Write([]byte(m.data))
		}
		if err != nil { // a write to memory does not fail
			panic(err)
		}
	}
	if err := z.Close(); err != nil {
		panic(err)
	}
	return b.Bytes()
}

const (
	xmlHead  = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n"
	relsHead = xmlHead + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`
	relType  = `http://schemas.openxmlformats.org/officeDocument/2006/relationships/`
	coreRel  = `<Relationship Id="rId9" Type="http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties" Target="docProps/core.xml"/>`
)

func rel(id int, kind, target string) string {
	return fmt.Sprintf(`<Relationship Id="rId%d" Type="%s%s" Target="%s"/>`, id, relType, kind, target)
}

func coreProps(title string) string {
	return xmlHead + `<cp:coreProperties xmlns:cp="http://schemas.openxmlformats.org/package/2006/metadata/core-properties" xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:dcterms="http://purl.org/dc/terms/" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance">` +
		`<dc:title>` + title + `</dc:title><dc:creator>Harbour Street Library</dc:creator><dc:language>en-GB</dc:language>` +
		`<dcterms:created xsi:type="dcterms:W3CDTF">2026-01-12T09:30:00Z</dcterms:created></cp:coreProperties>`
}

func contentTypes(overrides ...string) string {
	var b strings.Builder
	b.WriteString(xmlHead + `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Default Extension="png" ContentType="image/png"/><Override PartName="/docProps/core.xml" ContentType="application/vnd.openxmlformats-package.core-properties+xml"/>`)
	for i := 0; i < len(overrides); i += 2 {
		fmt.Fprintf(&b, `<Override PartName="/%s" ContentType="application/vnd.openxmlformats-officedocument.%s+xml"/>`, overrides[i], overrides[i+1])
	}
	return b.String() + `</Types>`
}

// chart is a small picture: three bars, as a PNG of one bit a pixel. It is
// written here and not by image/png, whose output differs from one version
// of Go to the next: the pages show the hash of its bytes.
func chart() []byte {
	const width, height = 120, 80
	const stride = 1 + width/8 // the filter of the row, then its pixels
	rows := make([]byte, stride*height)
	for i, h := range []int{38, 52, 70} {
		for y := height - h; y < height; y++ {
			for x := 10 + 38*i; x < 34+38*i; x++ {
				rows[y*stride+1+x/8] |= 0x80 >> (x % 8)
			}
		}
	}

	b := []byte("\x89PNG\r\n\x1a\n")
	chunk := func(kind string, data []byte) {
		b = binary.BigEndian.AppendUint32(b, uint32(len(data)))
		start := len(b)
		b = append(append(b, kind...), data...)
		b = binary.BigEndian.AppendUint32(b, crc32.ChecksumIEEE(b[start:]))
	}
	size := binary.BigEndian.AppendUint32(nil, width)
	size = binary.BigEndian.AppendUint32(size, height)
	chunk("IHDR", append(size, 1, 3, 0, 0, 0)) // one bit, from a palette
	chunk("PLTE", []byte{0xff, 0xff, 0xff, 0x1d, 0x4e, 0x89})
	// A zlib stream of one block, the last, that is stored.
	data := []byte{0x78, 0x01, 1}
	data = binary.LittleEndian.AppendUint16(data, uint16(len(rows)))
	data = binary.LittleEndian.AppendUint16(data, ^uint16(len(rows)))
	data = append(data, rows...)
	chunk("IDAT", binary.BigEndian.AppendUint32(data, adler32.Checksum(rows)))
	chunk("IEND", nil)
	return b
}

func reportDocx() []byte {
	const ns = `xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" xmlns:wp="http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing" xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:pic="http://schemas.openxmlformats.org/drawingml/2006/picture"`
	run := func(s string) string { return `<w:r><w:t xml:space="preserve">` + s + `</w:t></w:r>` }
	p := func(style, content string) string {
		return `<w:p><w:pPr><w:pStyle w:val="` + style + `"/></w:pPr>` + content + `</w:p>`
	}
	item := func(s string) string {
		return `<w:p><w:pPr><w:pStyle w:val="ListParagraph"/><w:numPr><w:ilvl w:val="0"/><w:numId w:val="1"/></w:numPr></w:pPr>` + run(s) + `</w:p>`
	}
	row := func(head bool, cells ...string) string {
		s := `<w:tr>`
		if head {
			s += `<w:trPr><w:tblHeader/></w:trPr>`
		}
		for _, c := range cells {
			s += `<w:tc><w:p>` + run(c) + `</w:p></w:tc>`
		}
		return s + `</w:tr>`
	}
	body := p("Title", run("Annual report 2025")) +
		p("Heading1", run("Visitors")) +
		p("Normal", run("The library had ")+`<w:r><w:rPr><w:b/></w:rPr><w:t>18,240 visitors</w:t></w:r>`+run(" in 2025, more than in any year before.")+
			`<w:r><w:footnoteReference w:id="2"/></w:r>`+run(" The figures are on ")+
			`<w:hyperlink r:id="rId5">`+run("our website")+`</w:hyperlink>`+run(".")) +
		`<w:tbl><w:tblPr/><w:tblGrid><w:gridCol/><w:gridCol/><w:gridCol/></w:tblGrid>` +
		row(true, "Quarter", "Adults", "Children") + row(false, "January to March", "2,710", "1,480") +
		row(false, "April to June", "2,955", "1,690") + `</w:tbl>` +
		p("Normal", `<w:r><w:drawing><wp:inline><wp:extent cx="1143000" cy="762000"/><wp:docPr id="1" name="Chart" descr="Bar chart: visitors in 2023, 2024 and 2025"/><a:graphic><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/picture"><pic:pic><pic:nvPicPr><pic:cNvPr id="1" name="chart.png"/><pic:cNvPicPr/></pic:nvPicPr><pic:blipFill><a:blip r:embed="rId4"/><a:stretch><a:fillRect/></a:stretch></pic:blipFill><pic:spPr/></pic:pic></a:graphicData></a:graphic></wp:inline></w:drawing></w:r>`) +
		p("Heading1", run("Plans for 2026")) +
		item("Open on Sundays") + item("Lend tools and musical instruments") +
		p("Normal", run("The reading room will be painted in ")+
			`<w:del w:id="7" w:author="M. Lindqvist" w:date="2026-01-09T10:00:00Z"><w:r><w:delText xml:space="preserve">March</w:delText></w:r></w:del>`+
			`<w:ins w:id="8" w:author="M. Lindqvist" w:date="2026-01-09T10:00:00Z">`+run("April")+`</w:ins>`+run("."))
	style := func(id, name, extra string) string {
		return `<w:style w:type="paragraph" w:styleId="` + id + `"><w:name w:val="` + name + `"/>` + extra + `</w:style>`
	}
	return pack(
		member{"[Content_Types].xml", contentTypes("word/document.xml", "wordprocessingml.document.main", "word/styles.xml", "wordprocessingml.styles", "word/numbering.xml", "wordprocessingml.numbering", "word/footnotes.xml", "wordprocessingml.footnotes")},
		member{"_rels/.rels", relsHead + rel(1, "officeDocument", "word/document.xml") + coreRel + `</Relationships>`},
		member{"docProps/core.xml", coreProps("Annual report 2025")},
		member{"word/document.xml", xmlHead + `<w:document ` + ns + `><w:body>` + body + `</w:body></w:document>`},
		member{"word/_rels/document.xml.rels", relsHead + rel(1, "styles", "styles.xml") + rel(2, "numbering", "numbering.xml") + rel(3, "footnotes", "footnotes.xml") + rel(4, "image", "media/chart.png") +
			`<Relationship Id="rId5" Type="` + relType + `hyperlink" Target="https://library.example/figures" TargetMode="External"/></Relationships>`},
		member{"word/styles.xml", xmlHead + `<w:styles ` + ns + `>` + style("Normal", "Normal", "") + style("Title", "Title", "") +
			style("Heading1", "heading 1", `<w:pPr><w:outlineLvl w:val="0"/></w:pPr>`) + style("ListParagraph", "List Paragraph", "") + `</w:styles>`},
		member{"word/numbering.xml", xmlHead + `<w:numbering ` + ns + `><w:abstractNum w:abstractNumId="0"><w:lvl w:ilvl="0"><w:start w:val="1"/><w:numFmt w:val="decimal"/><w:lvlText w:val="%1."/></w:lvl></w:abstractNum><w:num w:numId="1"><w:abstractNumId w:val="0"/></w:num></w:numbering>`},
		member{"word/footnotes.xml", xmlHead + `<w:footnotes ` + ns + `><w:footnote w:id="2"><w:p>` + run("Counted at the door; events in the courtyard are not included.") + `</w:p></w:footnote></w:footnotes>`},
		member{"word/media/chart.png", string(chart())},
	)
}

func visitorsXlsx() []byte {
	const ns = `xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"`
	text := func(ref, s string) string {
		return `<c r="` + ref + `" t="inlineStr"><is><t>` + s + `</t></is></c>`
	}
	var rows strings.Builder
	rows.WriteString(`<row r="1">` + text("A1", "Month") + text("B1", "Visitors") + text("C1", "Share of the year") + `</row>`)
	const year = 18240
	for i, m := range []struct {
		date, n int
		share   string
	}{{46023 - 365, 1410, "0.07730263157894737"}, {46023 - 365 + 31, 1322, "0.07247807017543859"}, {46023 - 365 + 59, 1458, "0.07993421052631579"}} {
		r := i + 2
		fmt.Fprintf(&rows, `<row r="%d"><c r="A%d" s="1"><v>%d</v></c><c r="B%d" s="2"><v>%d</v></c><c r="C%d" s="3"><f>B%d/%d</f><v>%s</v></c></row>`, r, r, m.date, r, m.n, r, r, year, m.share)
	}
	return pack(
		member{"[Content_Types].xml", contentTypes("xl/workbook.xml", "spreadsheetml.sheet.main", "xl/worksheets/sheet1.xml", "spreadsheetml.worksheet", "xl/tables/table1.xml", "spreadsheetml.table", "xl/styles.xml", "spreadsheetml.styles")},
		member{"_rels/.rels", relsHead + rel(1, "officeDocument", "xl/workbook.xml") + coreRel + `</Relationships>`},
		member{"docProps/core.xml", coreProps("Visitors 2025")},
		member{"xl/workbook.xml", xmlHead + `<workbook ` + ns + `><sheets><sheet name="First quarter" sheetId="1" r:id="rId1"/></sheets></workbook>`},
		member{"xl/_rels/workbook.xml.rels", relsHead + rel(1, "worksheet", "worksheets/sheet1.xml") + rel(2, "styles", "styles.xml") + `</Relationships>`},
		member{"xl/worksheets/sheet1.xml", xmlHead + `<worksheet ` + ns + `><sheetData>` + rows.String() + `</sheetData><tableParts count="1"><tablePart r:id="rId1"/></tableParts></worksheet>`},
		member{"xl/worksheets/_rels/sheet1.xml.rels", relsHead + rel(1, "table", "../tables/table1.xml") + `</Relationships>`},
		member{"xl/tables/table1.xml", xmlHead + `<table xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" id="1" name="Visitors" displayName="Visitors" ref="A1:C4"><tableColumns count="3"><tableColumn id="1" name="Month"/><tableColumn id="2" name="Visitors"/><tableColumn id="3" name="Share of the year"/></tableColumns></table>`},
		member{"xl/styles.xml", xmlHead + `<styleSheet ` + ns + `><numFmts count="1"><numFmt numFmtId="164" formatCode="mmmm\ yyyy"/></numFmts><fonts count="1"><font/></fonts><fills count="2"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill></fills><borders count="1"><border/></borders><cellStyleXfs count="1"><xf/></cellStyleXfs><cellXfs count="4"><xf/><xf numFmtId="164" applyNumberFormat="1"/><xf numFmtId="3" applyNumberFormat="1"/><xf numFmtId="10" applyNumberFormat="1"/></cellXfs></styleSheet>`},
	)
}

func messageEml(attachment []byte) []byte {
	b64 := base64.StdEncoding.EncodeToString(attachment)
	var lines strings.Builder
	for len(b64) > 76 {
		lines.WriteString(b64[:76] + "\r\n")
		b64 = b64[76:]
	}
	lines.WriteString(b64 + "\r\n")
	head := `From: Mira Lindqvist <mira@library.example>
To: Board <board@library.example>
Subject: Visitors in the first quarter
Date: Mon, 12 Jan 2026 10:15:00 +0100
Message-ID: <20260112-visitors@library.example>
MIME-Version: 1.0
Content-Type: multipart/mixed; boundary="part"

--part
Content-Type: text/plain; charset=utf-8

Dear all,

the figures for the first quarter are attached.

Mira

--part
Content-Type: application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
Content-Disposition: attachment; filename="visitors.xlsx"
Content-Transfer-Encoding: base64

`
	return []byte(strings.ReplaceAll(head, "\n", "\r\n") + lines.String() + "\r\n--part--\r\n")
}

const noticeHTML = `<!DOCTYPE html>
<html lang="en">
<head><title>Opening hours</title></head>
<body>
<h1>Opening hours</h1>
<p id="week">We are open from <strong>Tuesday to Saturday</strong>, 10:00 to 18:00.</p>
<table>
<caption>Reading room</caption>
<tr><th>Day</th><th>Hours</th></tr>
<tr><td>Tuesday</td><td>10:00 to 20:00</td></tr>
</table>
<p hidden>Draft: closed on 2 May.</p>
<!-- Check the holidays before printing. -->
</body>
</html>
`

// reportPDF is a report of two pages with an outline. It declares no
// structure, as most PDF files do not: headings and the table are told
// from fonts and ruled lines.
func reportPDF() []byte {
	text := func(font string, size, x, y int, s string) string {
		s = strings.NewReplacer(`\`, `\\`, "(", `\(`, ")", `\)`).Replace(s)
		return fmt.Sprintf("BT /%s %d Tf %d %d Td (%s) Tj ET\n", font, size, x, y, s)
	}
	one := text("B", 24, 72, 720, "Annual report 2025") +
		text("B", 16, 72, 680, "Visitors") +
		text("R", 11, 72, 656, "The library had 18,240 visitors in 2025, more than in any year before. Most of") +
		text("R", 11, 72, 642, "them came on Saturdays, and one in three was a child.")
	const top, height = 620, 20
	cols := []int{72, 222, 322, 422}
	for i, r := range [][3]string{{"Quarter", "Adults", "Children"}, {"January to March", "2,710", "1,480"}, {"April to June", "2,955", "1,690"}, {"July to September", "2,480", "1,935"}} {
		font := "R"
		if i == 0 {
			font = "B"
		}
		for c, s := range r {
			one += text(font, 11, cols[c]+6, top-height*(i+1)+6, s)
		}
	}
	for i := range 5 {
		one += fmt.Sprintf("%d %d m %d %d l S\n", cols[0], top-height*i, cols[3], top-height*i)
	}
	for _, x := range cols {
		one += fmt.Sprintf("%d %d m %d %d l S\n", x, top, x, top-height*4)
	}
	two := text("B", 16, 72, 720, "Plans for 2026") +
		text("R", 11, 72, 696, "The library will open on Sundays from March, and will lend tools and musical") +
		text("R", 11, 72, 682, "instruments. The reading room will be painted in April.")
	page := func(content int) string {
		return fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /R 7 0 R /B 8 0 R >> >> /Contents %d 0 R >>", content)
	}
	stream := func(s string) string { return fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(s), s) }
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R /Outlines 9 0 R /Lang (en-GB) >>",
		"<< /Type /Pages /Kids [3 0 R 4 0 R] /Count 2 >>",
		page(5), page(6), stream(one), stream(two),
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>",
		"<< /Type /Outlines /First 10 0 R /Last 11 0 R /Count 2 >>",
		"<< /Title (Visitors) /Parent 9 0 R /Next 11 0 R /Dest [3 0 R /XYZ 72 700 null] >>",
		"<< /Title (Plans for 2026) /Parent 9 0 R /Prev 10 0 R /Dest [4 0 R /XYZ 72 740 null] >>",
		"<< /Title (Annual report 2025) /Author (Harbour Street Library) /CreationDate (D:20260112093000Z) >>",
	}
	var b bytes.Buffer
	b.WriteString("%PDF-1.7\n")
	at := make([]int, len(objects))
	for i, o := range objects {
		at[i] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for _, n := range at {
		fmt.Fprintf(&b, "%010d 00000 n \n", n)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R /Info 12 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xref)
	return b.Bytes()
}
