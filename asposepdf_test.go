// use:
// go test -v

package asposepdf

import (
	"encoding/base64"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
)

func assert_check_types(t *testing.T, left any, right any) {
	if reflect.TypeOf(left) != reflect.TypeOf(right) {
		t.Fatalf("Different types: %v (type %v) and %v (type %v)", left, reflect.TypeOf(left), right, reflect.TypeOf(right))
	}
}

func assert_eq(t *testing.T, left any, right any) {
	assert_check_types(t, left, right)
	if !reflect.DeepEqual(left, right) {
		t.Errorf("%v != %v", left, right)
	}
}

func assert_ne(t *testing.T, left any, right any) {
	assert_check_types(t, left, right)
	if reflect.DeepEqual(left, right) {
		t.Errorf("%v == %v", left, right)
	}
}

func TestNewAndSave(t *testing.T) {

	pdf_new_filename := fmt.Sprintf("%s/new.pdf", t.TempDir())

	pdf_new, err := New()
	if err != nil {
		t.Fatalf("New(): %v", err)
	}
	defer pdf_new.Close()
	err = pdf_new.SaveAs(pdf_new_filename)
	if err != nil {
		t.Errorf("SaveAs(%s): %v", pdf_new_filename, err)
	} else {
		pdf_empty, err := Open(pdf_new_filename)
		if err != nil {
			t.Fatalf("Open(%s): %v", pdf_new_filename, err)
		}
		defer pdf_empty.Close()
		err = pdf_empty.Save()
		if err != nil {
			t.Errorf("Save(%s): %v", pdf_new_filename, err)
		}
	}

	// Check file size != 0
	fi, err := os.Stat(pdf_new_filename)
	if err != nil {
		t.Errorf("Stat(%s): %v", pdf_new_filename, err)
	}
	assert_ne(t, int64(0), fi.Size())
}

func TestMergeDocuments(t *testing.T) {
	// Create the first PDF-document
	pdf1, err := New()
	if err != nil {
		t.Fatalf("New(): %v", err)
	}
	defer pdf1.Close()

	// Add one empty page to the first PDF-document
	_ = pdf1.PageAdd()

	// Create the second PDF-document
	pdf2, err := New()
	if err != nil {
		t.Fatalf("New(): %v", err)
	}
	defer pdf2.Close()

	// Add one empty page to the second PDF-document
	_ = pdf2.PageAdd()

	// Create the third PDF-document
	pdf3, err := New()
	if err != nil {
		t.Fatalf("New(): %v", err)
	}
	defer pdf3.Close()

	// Add two empty pages to the third PDF-document
	for i := 0; i < 2; i++ {
		_ = pdf3.PageAdd()
	}

	// Merge all three documents
	mergedDoc, err := MergeDocuments([]*Document{pdf1, pdf2, pdf3})
	if err != nil {
		t.Fatalf("MergeDocuments(): %v", err)
	}
	defer mergedDoc.Close()

	// Check the page count in the merged document (should be 4 pages)
	mergedPageCount, err := mergedDoc.PageCount()
	if err != nil {
		t.Errorf("PageCount(): %v", err)
	}
	assert_eq(t, mergedPageCount, int32(4))
}

func TestSplitDocument(t *testing.T) {
	// Create a PDF-document with 4 pages
	pdf, err := New()
	if err != nil {
		t.Fatalf("New(): %v", err)
	}
	defer pdf.Close()

	for i := 0; i < 4; i++ {
		_ = pdf.PageAdd()
	}

	// Split the PDF-document into 3 parts: pages 1-2, page 3, pages 4 to end
	pdfs, err := SplitDocument(pdf, "1-2;3;4-")
	if err != nil {
		t.Fatalf("SplitDocument(): %v", err)
	}

	if len(pdfs) != 3 {
		t.Errorf("expected 3 split documents, got %d", len(pdfs))
	}

	// Defer closing all PDF-documents
	for _, doc := range pdfs {
		defer doc.Close()
	}

	// Check page counts for each resulting PDF-document
	if len(pdfs) == 3 {
		count1, _ := pdfs[0].PageCount()
		assert_eq(t, count1, int32(2))

		count2, _ := pdfs[1].PageCount()
		assert_eq(t, count2, int32(1))

		count3, _ := pdfs[2].PageCount()
		assert_eq(t, count3, int32(1))
	}
}

func TestSplit(t *testing.T) {
	// Create a PDF-document with 4 pages
	pdf, err := New()
	if err != nil {
		t.Fatalf("New(): %v", err)
	}
	defer pdf.Close()

	for i := 0; i < 4; i++ {
		_ = pdf.PageAdd()
	}

	// Split the PDF-document into 3 parts: pages 1-2, page 3, pages 4 to end
	pdfs, err := pdf.Split("1-2;3;4-")
	if err != nil {
		t.Fatalf("Split(): %v", err)
	}

	if len(pdfs) != 3 {
		t.Errorf("expected 3 split documents, got %d", len(pdfs))
	}

	// Defer closing all PDF-documents
	for _, doc := range pdfs {
		defer doc.Close()
	}

	// Check page counts for each resulting PDF-document
	if len(pdfs) == 3 {
		count1, _ := pdfs[0].PageCount()
		assert_eq(t, count1, int32(2))

		count2, _ := pdfs[1].PageCount()
		assert_eq(t, count2, int32(1))

		count3, _ := pdfs[2].PageCount()
		assert_eq(t, count3, int32(1))
	}
}

func TestSplitAtPage(t *testing.T) {
	// Create a PDF-document with 4 pages
	pdf, err := New()
	if err != nil {
		t.Fatalf("New(): %v", err)
	}
	defer pdf.Close()

	for i := 0; i < 4; i++ {
		_ = pdf.PageAdd()
	}

	// Split the PDF-document into two parts: first 2 pages, and remaining pages
	left, right, err := SplitAtPage(pdf, 2)
	if err != nil {
		t.Fatalf("SplitAtPage(): %v", err)
	}

	// Defer closing both PDF-documents
	defer left.Close()
	defer right.Close()

	// Check page counts for each resulting PDF-document
	countLeft, _ := left.PageCount()
	assert_eq(t, countLeft, int32(2))

	countRight, _ := right.PageCount()
	assert_eq(t, countRight, int32(2))
}

func TestSplitAt(t *testing.T) {
	// Create a PDF-document with 4 pages
	pdf, err := New()
	if err != nil {
		t.Fatalf("New(): %v", err)
	}
	defer pdf.Close()

	for i := 0; i < 4; i++ {
		_ = pdf.PageAdd()
	}

	// Use the SplitAt method to split the document into two parts at page 2
	left, right, err := pdf.SplitAt(2)
	if err != nil {
		t.Fatalf("SplitAt(): %v", err)
	}

	// Defer closing both resulting documents
	defer left.Close()
	defer right.Close()

	// Check page counts for each resulting PDF-document
	countLeft, _ := left.PageCount()
	assert_eq(t, countLeft, int32(2))

	countRight, _ := right.PageCount()
	assert_eq(t, countRight, int32(2))
}

func TestPages(t *testing.T) {
	// Create a PDF-document with 4 pages
	pdf, err := New()
	if err != nil {
		t.Fatalf("New(): %v", err)
	}
	defer pdf.Close()

	// Add page
	_ = pdf.PageAdd()
	// Set page size
	_ = pdf.PageSetSize(1, PageSizeA1)
	// Insert page at first position
	_ = pdf.PageInsert(1)
	// Delete first page
	_ = pdf.PageDelete(1)
	// Gets number of pages
	page_count, _ := pdf.PageCount()
	// The number of pages must be equal to 1
	assert_eq(t, page_count, int32(1))
}

func TestStats(t *testing.T) {
	// Create a PDF-document with 4 pages
	pdf, err := New()
	if err != nil {
		t.Fatalf("New(): %v", err)
	}
	defer pdf.Close()

	// Text with stamp: "Evaluation Only. Created with Aspose.PDF ..."

	// Add page
	_ = pdf.PageAdd()
	// Save
	_ = pdf.SaveAs(fmt.Sprintf("%s/stat.pdf", t.TempDir()))

	// Word count
	word_count, _ := pdf.WordCount()
	// The number of word count must be equal to 12
	assert_eq(t, word_count, int32(12))
	// Character count
	character_count, _ := pdf.CharacterCount()
	// The number of character count must be equal to 74
	assert_eq(t, character_count, int32(74))

	// Word count on first page
	page_word_count, _ := pdf.PageWordCount(1)
	// The number of word count must be equal to 12
	assert_eq(t, page_word_count, int32(12))
	// Character count on first page
	page_character_count, _ := pdf.PageCharacterCount(1)
	// The number of character count must be equal to 74
	assert_eq(t, page_character_count, int32(74))

	// First page is blank? No. Evaluation stamp
	page_is_blank, _ := pdf.PageIsBlank(1)
	assert_eq(t, page_is_blank, false)
}

func TestAppend(t *testing.T) {
	// Create the first PDF-document
	pdf1, err := New()
	if err != nil {
		t.Fatalf("New(): %v", err)
	}
	defer pdf1.Close()

	// Add two empty pages to the first PDF-document
	for i := 0; i < 2; i++ {
		_ = pdf1.PageAdd()
	}

	// Check the page count in the first PDF-document (should be 2 pages)
	page_count1, _ := pdf1.PageCount()
	assert_eq(t, page_count1, int32(2))

	// Create the second PDF-document
	pdf2, err := New()
	if err != nil {
		t.Fatalf("New(): %v", err)
	}
	defer pdf2.Close()

	// Add two empty pages to the second PDF-document
	for i := 0; i < 2; i++ {
		_ = pdf2.PageAdd()
	}

	// Check the page count in the second PDF-document (should be 2 pages)
	page_count2, _ := pdf2.PageCount()
	assert_eq(t, page_count2, int32(2))

	// Append pages from the second PDF-document to the first
	err = pdf1.Append(pdf2)
	if err != nil {
		t.Errorf("Append(): %v", err)
	}

	// Check the page count in the first PDF-document after appending (should be 4 pages)
	page_count1_after_append, _ := pdf1.PageCount()
	assert_eq(t, page_count1_after_append, int32(4))
}

func TestAppendPages(t *testing.T) {
	// Create a PDF document with exactly 4 pages
	pdf4pages, err := New()
	if err != nil {
		t.Fatalf("New(): %v", err)
	}
	defer pdf4pages.Close()

	for i := 0; i < 4; i++ {
		_ = pdf4pages.PageAdd()
	}

	page_count, _ := pdf4pages.PageCount()
	assert_eq(t, page_count, int32(4))

	tests := []struct {
		name      string
		pagerange string
		wantPages int32
	}{
		{"EmptyRangeMeansAll", "", 4},
		{"DashMeansAll", "-", 4},
		{"FirstThreePages", "-3", 3},
		{"SecondToEnd", "2-", 3},
		{"SpecificPages134", "1,3,4", 3},
		{"OnlyPage2", "2", 1},
		{"Range2To3", "2-3", 2},
		{"NonSequential", "1,2,4", 3},
		{"AllPagesExplicit", "1,2,3,4", 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a new empty document for each test case
			pdftest, err := New()
			if err != nil {
				t.Fatalf("New(): %v", err)
			}
			defer pdftest.Close()

			// Append selected pages from pdf4pages
			err = pdftest.AppendPages(pdf4pages, tt.pagerange)
			if err != nil {
				t.Errorf("AppendPages(%q): %v", tt.pagerange, err)
			}

			// Check that the page count matches expected result
			count, _ := pdftest.PageCount()
			assert_eq(t, count, tt.wantPages)
		})
	}
}

func TestExtractText(t *testing.T) {
	// Create a new document
	doc, err := New()
	if err != nil {
		t.Fatalf("New(): %v", err)
	}
	defer doc.Close()

	// Add a page and some text
	if err := doc.PageAdd(); err != nil {
		t.Fatalf("PageAdd(): %v", err)
	}
	expectedText := "This is a test text for extraction"
	if err := doc.PageAddText(1, expectedText); err != nil {
		t.Fatalf("PageAddText(): %v", err)
	}

	// Save to apply changes
	if err := doc.Save(); err != nil {
		t.Fatalf("Save(): %v", err)
	}

	// Extract text
	extracted, err := doc.ExtractText()
	if err != nil {
		t.Fatalf("ExtractText(): %v", err)
	}

	// Validate that extracted text contains the inserted text
	if len(extracted) == 0 {
		t.Errorf("Extracted text is empty")
	}
	if !strings.Contains(extracted, "test text") {
		t.Errorf("Extracted text does not contain expected content.\nGot: %s", extracted)
	}
}

func TestConvertFromPDF(t *testing.T) {
	type conversion struct {
		name string
		fn   func(doc *Document, path string) error
	}

	conversions := []conversion{
		{"SaveDocX", func(doc *Document, path string) error { return doc.SaveDocX(path) }},
		{"SaveDocXEnhanced", func(doc *Document, path string) error { return doc.SaveDocXEnhanced(path) }},
		{"SaveDoc", func(doc *Document, path string) error { return doc.SaveDoc(path) }},
		{"SaveXlsX", func(doc *Document, path string) error { return doc.SaveXlsX(path) }},
		{"SaveTxt", func(doc *Document, path string) error { return doc.SaveTxt(path) }},
		{"SavePptX", func(doc *Document, path string) error { return doc.SavePptX(path) }},
		{"SaveXps", func(doc *Document, path string) error { return doc.SaveXps(path) }},
		{"SaveTeX", func(doc *Document, path string) error { return doc.SaveTeX(path) }},
		{"SaveEpub", func(doc *Document, path string) error { return doc.SaveEpub(path) }},
		{"SaveBooklet", func(doc *Document, path string) error { return doc.SaveBooklet(path) }},
		{"SaveNUp", func(doc *Document, path string) error { return doc.SaveNUp(path, 2, 2) }},
		{"SaveMarkdown", func(doc *Document, path string) error { return doc.SaveMarkdown(path) }},
		{"SaveTiff", func(doc *Document, path string) error { return doc.SaveTiff(path) }},
		{"SaveTiffWithDPI", func(doc *Document, path string) error { return doc.SaveTiff(path, 150) }},
		{"SaveSvgZip", func(doc *Document, path string) error { return doc.SaveSvgZip(path) }},
		{"ExportFdf", func(doc *Document, path string) error { return doc.ExportFdf(path) }},
		{"ExportXfdf", func(doc *Document, path string) error { return doc.ExportXfdf(path) }},
		{"ExportXml", func(doc *Document, path string) error { return doc.ExportXml(path) }},
		{"PageToJpg", func(doc *Document, path string) error { return doc.PageToJpg(1, 150, path) }},
		{"PageToPng", func(doc *Document, path string) error { return doc.PageToPng(1, 150, path) }},
		{"PageToBmp", func(doc *Document, path string) error { return doc.PageToBmp(1, 150, path) }},
		{"PageToTiff", func(doc *Document, path string) error { return doc.PageToTiff(1, 150, path) }},
		{"PageToSvg", func(doc *Document, path string) error { return doc.PageToSvg(1, path) }},
		{"PageToPdf", func(doc *Document, path string) error { return doc.PageToPdf(1, path) }},
		{"PageToDICOM", func(doc *Document, path string) error { return doc.PageToDICOM(1, 150, path) }},
	}

	for _, conv := range conversions {
		t.Run(conv.name, func(t *testing.T) {
			// Create new document
			doc, err := New()
			if err != nil {
				t.Fatalf("New(): %v", err)
			}
			defer doc.Close()

			// Add one page with text
			if err := doc.PageAdd(); err != nil {
				t.Fatalf("PageAdd(): %v", err)
			}
			if err := doc.PageAddText(1, fmt.Sprintf("Test conversion for %s", conv.name)); err != nil {
				t.Fatalf("PageAddText(): %v", err)
			}

			// Save document before conversion
			if err := doc.Save(); err != nil {
				t.Fatalf("Save(): %v", err)
			}

			// Prepare output path
			outputPath := fmt.Sprintf("%s/output", t.TempDir())

			// Call conversion function
			if err := conv.fn(doc, outputPath); err != nil {
				t.Errorf("%s failed: %v", conv.name, err)
			}

			// Check file was created and is non-zero
			info, err := os.Stat(outputPath)
			if err != nil {
				t.Errorf("Stat(%s): %v", outputPath, err)
			} else {
				assert_ne(t, int64(0), info.Size())
			}
		})
	}
}

func TestOrganize(t *testing.T) {
	const (
		imagePngBase64 = "iVBORw0KGgoAAAANSUhEUgAAAGQAAAAyCAIAAAAlV+npAAAAAXNSR0IArs4c6QAAAARnQU1BAACxjwv8YQUAAAAJcEhZcwAADsMAAA7DAcdvqGQAAAT6SURBVGhD7ZptTFtVGIBbyqUrbddALRA/gtuYEzs2J5sRBQPZcEUgAwvBDQxOUZP5ScwSl/jDfzPxx4wfi3M4rYNVAkwWZygy4w/RkoyxzVkZg4nMNBaQkVKgdP3At56TI8y2XPWe23MTnx/AfeHXk/c8vTcX+eLioux/+JGAv0uTQDDQ7xzAF/SRtqz9Pa8XWcp6x+z4mjISPoadg6crW2vhB02Suqu2Iz8zD83pIdXN+mV6bO+pfSpd6KFSbVDlKWkxi7BfkpQFqapuq/cpp4vrklO2ObfvSUa+bMM9+C/oIElZkCrH3Ln7diSFDBPh6/QJ5KvcWtPu6PzzT6ggPVmQqiOD76/dGkzJuY5HQPqEqUHJaf27O56i50tigYdUbTlSsNo4ual8AY+WwHn0tiaf38NZzceqjBV4KhxS2iySqnsfWI1Hy/Frpx597NZAKAj7NTJ1FU+FQ0qyXuzavyxVkXBNzMHXuk01Wfp1aCIgkpH12aV2y3DTzalajuJ62kCve2Pa9rslb+GRoEhDFpypZ754yZAVWFPgxaNInP9uRuHVQrA0Sg0eCYoEZC34FyBVcGcQLVWIa3b15Egi7NTG9HvwSGgkIKux+8CQ92LsVM0M6of75DVr6p7cEn4AogTrsnim6qzNt05ppJQqAtOy/lGq2qo/pZQqAruyZn2zla21PFN1tPyduw134RE12JUFd1VXfQ4+qapf3/B4ThUe0YRRWZ+cb2kdbeaTqg2qzYd2HsQjyrAo68fxn2CteKfKsopbhUeUYU4WpAqe7PinisZjTTSoy4I1gbtKfMEDPqmavpQqZqoIdGW1Ozq3HS0sPr4L9gWPYsInVQmTaQNnboiZKgJFWWAKDtRCwNd7ra+kxbyiL56putAndqoItGQhU5zWb96bsbmQO+f+PrYvnndVo9+qxE8VgYosYsrUoPRlXrmjcMr4cEJsX3Cn7gyOrJiqn/sV4qeKILyspab82ik0zMidARHIl8szjoaED85+dOrXNmZTRRBYVkRTCBCx9ZGwryJL6VJfF377obH7AMupIggpq/liazRTCJ0x7GvMP0R8wamsbquXq718UnW88sO4pIogmCxYkCc+fzYQChYUGyKaQtzki3+qnst+viK7DI/ihJCvwt62H4YDpdKFdr6wGODCLw6i4Xak9n91Q+2/ZY77HVIV4wBCqnqa543qXPvTZxIViXgaJ4Q8hq/k7YP6et0J3e/JuQUdnkYC7ReY4pMqpS8FUhV3U4DwL1nJfkUrF8E7bNDo5cHUqAcQUgUH8ITJGvcDiKDyRjrGZyJ/IFVwrwCpOmR6E4/iDa3X9//RF1OpIgh/U4qoMlZYzcf8Hs7W5OM8ejzlDVOpItCSBfxrX+iu6uNdh+9MycQjNqAoC1jqC04WnsaEnbuqvyPGvxydHrJBv4Iqz/Y9ybL0qJ99AJupItDdLETZBlNXbQc82X19Yl42Hmu/2EwVQQxZQH5m3oq+yAMga6kiiCQLiO0LperlnFdhDfGIPcRo1lJ6x+wlLeZwv3YnyzJwv1CqcnUPflP/JZsHECHeZiH+2i/rvG/UgIaQKniohs9Nlk0BYm8W4vLklSJLqVvhur8wxemadl6WnSw7aVpfjH/NKvGRBSBfrtnwSXwtv/HgjjfQnGXiJgtAvrJS1zKeKkI8ZQHgS5Okvl13G75mmzjLkhIy2R/qB+VUhKQ5zAAAAABJRU5ErkJggg=="
	)

	// Decode Base64 data to byte slices
	imagePngBytes, _ := base64.StdEncoding.DecodeString(imagePngBase64)

	type organizeFunction struct {
		name string
		fn   func(doc *Document) error
	}

	organizeFunctions := []organizeFunction{
		{"Optimize", (*Document).Optimize},
		{"OptimizeResource", (*Document).OptimizeResource},
		{"OptimizeFileSize", func(doc *Document) error { return doc.OptimizeFileSize(25) }},
		{"Grayscale", (*Document).Grayscale},
		{"Rotate", func(doc *Document) error { return doc.Rotate(RotationOn270) }},
		{"Crop", func(doc *Document) error { return doc.Crop(5) }},
		{"SetBackground", func(doc *Document) error { return doc.SetBackground(255, 255, 200) }},
		{"ReplaceText", func(doc *Document) error {
			_ = doc.PageAddText(1, "Hello World")
			return doc.ReplaceText("Hello", "Hi")
		}},
		{"ReplaceFont", func(doc *Document) error { return doc.ReplaceText("Times", "Courier") }},
		{"AddPageNum", (*Document).AddPageNum},
		{"AddTextHeader", func(doc *Document) error { return doc.AddTextHeader("Header") }},
		{"AddTextFooter", func(doc *Document) error { return doc.AddTextFooter("Footer") }},
		{"AddWatermark", func(doc *Document) error {
			return doc.AddWatermark("Watermark", "Arial", 16, "#010101", 100, 100, 45, true, 0.5)
		}},
		{"Flatten", (*Document).Flatten},
		{"EmbedFonts", (*Document).EmbedFonts},
		{"UnembedFonts", (*Document).UnembedFonts},
		{"RemoveAnnotations", (*Document).RemoveAnnotations},
		{"RemoveAttachments", (*Document).RemoveAttachments},
		{"RemoveBlankPages", (*Document).RemoveBlankPages},
		{"RemoveBookmarks", (*Document).RemoveBookmarks},
		{"RemoveHiddenText", (*Document).RemoveHiddenText},
		{"RemoveImages", (*Document).RemoveImages},
		{"RemoveJavaScripts", (*Document).RemoveJavaScripts},
		{"RemoveTables", (*Document).RemoveTables},
		{"RemoveWatermarks", (*Document).RemoveWatermarks},
		{"RemoveTextHeaders", (*Document).RemoveTextHeaders},
		{"RemoveTextFooters", (*Document).RemoveTextFooters},
		{"AddStamp", func(doc *Document) error {
			return doc.AddStamp("Stamp", imagePngBytes, true, 100, 100, 50, 50, RotationOn180, 0.5)
		}},
		{"PageRotate", func(doc *Document) error { return doc.PageRotate(1, RotationOn270) }},
		{"PageCrop", func(doc *Document) error { return doc.PageCrop(1, 9.25) }},
		{"PageSetSize", func(doc *Document) error { return doc.PageSetSize(1, PageSizeA1) }},
		{"PageGrayscale", func(doc *Document) error { return doc.PageGrayscale(1) }},
		{"PageAddText", func(doc *Document) error { return doc.PageAddText(1, "Page-level text") }},
		{"PageReplaceText", func(doc *Document) error {
			_ = doc.PageAddText(1, "Replace me")
			return doc.PageReplaceText(1, "Replace", "Changed")
		}},
		{"PageReplaceFont", func(doc *Document) error { return doc.PageReplaceText(1, "Times", "Courier") }},
		{"PageAddPageNum", func(doc *Document) error { return doc.PageAddPageNum(1) }},
		{"PageAddTextHeader", func(doc *Document) error { return doc.PageAddTextHeader(1, "Page Header") }},
		{"PageAddTextFooter", func(doc *Document) error { return doc.PageAddTextFooter(1, "Page Footer") }},
		{"PageAddWatermark", func(doc *Document) error {
			return doc.PageAddWatermark(1, "Watermark", "Arial", 16, "#010101", 100, 100, 45, true, 0.5)
		}},
		{"PageRemoveAnnotations", func(doc *Document) error { return doc.PageRemoveAnnotations(1) }},
		{"PageRemoveHiddenText", func(doc *Document) error { return doc.PageRemoveHiddenText(1) }},
		{"PageRemoveImages", func(doc *Document) error { return doc.PageRemoveImages(1) }},
		{"PageRemoveTables", func(doc *Document) error { return doc.PageRemoveTables(1) }},
		{"PageRemoveWatermarks", func(doc *Document) error { return doc.PageRemoveWatermarks(1) }},
		{"PageRemoveHeaders", func(doc *Document) error { return doc.PageRemoveTextHeaders(1) }},
		{"PageRemoveFooters", func(doc *Document) error { return doc.PageRemoveTextFooters(1) }},
		{"PageMergeLayers", func(doc *Document) error { return doc.PageMergeLayers(1, "newLayerName") }},
		{"PageLayers", func(doc *Document) error {
			layers, err := doc.PageLayers(1)
			t.Logf("Page layers: %+v", layers)
			return err
		}},
		{"PageAddStamp", func(doc *Document) error {
			return doc.PageAddStamp(1, "PageStamp", imagePngBytes, false, 50, 50, 20, 20, RotationOn90, 0.3)
		}},
	}

	for _, test := range organizeFunctions {
		t.Run(test.name, func(t *testing.T) {
			doc, err := New()
			if err != nil {
				t.Fatalf("New(): %v", err)
			}
			defer doc.Close()

			if err := doc.PageAdd(); err != nil {
				t.Fatalf("PageAdd(): %v", err)
			}

			if err := test.fn(doc); err != nil {
				t.Errorf("%s(): %v", test.name, err)
			}

			outputPath := fmt.Sprintf("%s/output.pdf", t.TempDir())
			if err := doc.SaveAs(outputPath); err != nil {
				t.Errorf("SaveAs(): %v", err)
			}

			info, err := os.Stat(outputPath)
			if err != nil {
				t.Errorf("Stat(%s): %v", outputPath, err)
			} else {
				assert_ne(t, int64(0), info.Size())
			}
		})
	}
}

func TestRepair(t *testing.T) {

	tmpDir := t.TempDir()
	filePath := fmt.Sprintf("%s/input.pdf", tmpDir)

	doc, err := New()
	if err != nil {
		t.Fatalf("New(): %v", err)
	}
	defer doc.Close()

	if err := doc.PageAdd(); err != nil {
		t.Fatalf("PageAdd(): %v", err)
	}
	if err := doc.SaveAs(filePath); err != nil {
		t.Fatalf("SaveAs(%s): %v", filePath, err)
	}

	reopenDoc, err := Open(filePath)
	if err != nil {
		t.Fatalf("Open(%s): %v", filePath, err)
	}
	defer reopenDoc.Close()

	if err := reopenDoc.Repair(); err != nil {
		t.Errorf("Repair(): %v", err)
	}
}

func TestBytes(t *testing.T) {

	pdf, err := New()
	if err != nil {
		t.Fatalf("New(): %v", err)
	}
	defer pdf.Close()

	data, err := pdf.Bytes()
	if err != nil {
		t.Fatalf("Bytes(): %v", err)
	}

	// Assert that the byte slice is not empty
	assert_ne(t, int64(0), int64(len(data)))
}

func TestEncryptDecrypt(t *testing.T) {
	filename := fmt.Sprintf("%s/secure.pdf", t.TempDir())

	// Create new PDF
	pdf, err := New()
	if err != nil {
		t.Fatalf("New(): %v", err)
	}
	defer pdf.Close()

	// CHECK: Initial state should be NOT encrypted
	isEnc, err := pdf.IsEncrypted()
	assert_eq(t, isEnc, false)

	// Save original
	if err := pdf.SaveAs(filename); err != nil {
		t.Fatalf("SaveAs(): %v", err)
	}

	// Encrypt PDF
	userPass := "user123"
	ownerPass := "owner123"
	perms := PrintDocument | ModifyContent | FillForm

	err = pdf.Encrypt(userPass, ownerPass, perms, AESx128, true)
	if err != nil {
		t.Fatalf("Encrypt(): %v", err)
	}

	// CHECK: Status should be encrypted after Encrypt() call
	isEnc, err = pdf.IsEncrypted()
	assert_eq(t, isEnc, true)

	// Save encrypted PDF
	if err := pdf.SaveAs(filename); err != nil {
		t.Fatalf("SaveAs(encrypted): %v", err)
	}

	// Try open without password - must fail
	_, err = Open(filename)
	if err == nil {
		t.Fatalf("Open() without password must fail")
	}

	// Open with password - must succeed
	pdf2, err := OpenWithPassword(filename, ownerPass)
	if err != nil {
		t.Fatalf("OpenWithPassword(): %v", err)
	}
	defer pdf2.Close()

	// CHECK: Opened protected document must still report as encrypted
	isEnc, err = pdf2.IsEncrypted()
	assert_eq(t, isEnc, true)

	// Decrypt PDF
	if err := pdf2.Decrypt(); err != nil {
		t.Fatalf("Decrypt(): %v", err)
	}

	// CHECK: Status should return to false after Decrypt()
	isEnc, err = pdf2.IsEncrypted()
	assert_eq(t, isEnc, false)

	// Save decrypted PDF
	if err := pdf2.SaveAs(filename); err != nil {
		t.Fatalf("SaveAs(decrypted): %v", err)
	}

	// Now opening without password must work
	_, err = Open(filename)
	if err != nil {
		t.Fatalf("Open(decrypted): %v", err)
	}
}

func TestPermissions(t *testing.T) {
	filename := fmt.Sprintf("%s/perms.pdf", t.TempDir())

	pdf, err := New()
	if err != nil {
		t.Fatalf("New(): %v", err)
	}
	defer pdf.Close()

	if err := pdf.SaveAs(filename); err != nil {
		t.Fatalf("SaveAs(): %v", err)
	}

	userPass := "user123"
	ownerPass := "owner123"
	expectedPerms := ExtractContent | ModifyTextAnnotations | PrintingQuality

	// Set permissions
	if err := pdf.SetPermissions(userPass, ownerPass, expectedPerms); err != nil {
		t.Fatalf("SetPermissions(): %v", err)
	}

	if err := pdf.SaveAs(filename); err != nil {
		t.Fatalf("SaveAs(): %v", err)
	}

	// Open the file with password
	pdf2, err := OpenWithPassword(filename, userPass)
	if err != nil {
		t.Fatalf("OpenWithPassword(): %v", err)
	}
	defer pdf2.Close()

	// Get permissions
	perms, err := pdf2.GetPermissions()
	if err != nil {
		t.Fatalf("GetPermissions(): %v", err)
	}

	// Compare results
	assert_eq(t, perms, expectedPerms)
}

func TestOpenWithPasswordWrongPass(t *testing.T) {
	filename := fmt.Sprintf("%s/passfail.pdf", t.TempDir())

	pdf, err := New()
	if err != nil {
		t.Fatalf("New(): %v", err)
	}
	defer pdf.Close()

	userPass := "user123"
	ownerPass := "owner123"

	// Encrypt
	err = pdf.Encrypt(userPass, ownerPass, PrintDocument, AESx128, false)
	if err != nil {
		t.Fatalf("Encrypt(): %v", err)
	}

	if err := pdf.SaveAs(filename); err != nil {
		t.Fatalf("SaveAs(): %v", err)
	}

	// Wrong password must fail
	_, err = OpenWithPassword(filename, "badpass")
	if err == nil {
		t.Fatalf("OpenWithPassword() must fail with wrong password")
	}
}

func TestPermissionsCombination(t *testing.T) {
	all := PrintDocument |
		ModifyContent |
		ExtractContent |
		ModifyTextAnnotations |
		FillForm |
		ExtractContentWithDisabilities |
		AssembleDocument |
		PrintingQuality

	userPass := "user123"
	ownerPass := "owner123"

	pdf, err := New()
	if err != nil {
		t.Fatalf("New(): %v", err)
	}
	defer pdf.Close()

	if err := pdf.SetPermissions(userPass, ownerPass, all); err != nil {
		t.Fatalf("SetPermissions(): %v", err)
	}

	got, err := pdf.GetPermissions()
	if err != nil {
		t.Fatalf("GetPermissions(): %v", err)
	}

	assert_eq(t, got, all)
}

func TestEncryptAlgorithms(t *testing.T) {
	filename := fmt.Sprintf("%s/cryptoall.pdf", t.TempDir())

	userPass := "user123"
	ownerPass := "owner123"

	tests := []struct {
		algo     CryptoAlgorithm
		usePdf20 bool
	}{
		{RC4x40, false},
		{RC4x128, false},
		{AESx128, false},
		{AESx128, true},
		{AESx256, false},
		{AESx256, true},
	}

	perms := PrintDocument

	base, err := New()
	if err != nil {
		t.Fatalf("New(): %v", err)
	}
	defer base.Close()

	if err := base.SaveAs(filename); err != nil {
		t.Fatalf("SaveAs(): %v", err)
	}

	for _, tt := range tests {
		// open fresh copy before encrypting
		pdf, err := Open(filename)
		if err != nil {
			t.Fatalf("Open(): %v", err)
		}

		// encrypt with selected algorithm
		err = pdf.Encrypt(userPass, ownerPass, perms, tt.algo, tt.usePdf20)
		if err != nil {
			t.Fatalf("Encrypt(%v,usePdf20=%v): %v", tt.algo, tt.usePdf20, err)
		}

		cryptfilename := fmt.Sprintf("%s/cryptoall_%v_%t.pdf", t.TempDir(), tt.algo, tt.usePdf20)

		if err := pdf.SaveAs(cryptfilename); err != nil {
			t.Fatalf("SaveAs(%v,usePdf20=%v): %v", tt.algo, tt.usePdf20, err)
		}
		pdf.Close()

		// verify password-protected open works
		_, err = OpenWithPassword(cryptfilename, userPass)
		if err != nil {
			t.Fatalf("OpenWithPassword(%v,usePdf20=%v): %v", tt.algo, tt.usePdf20, err)
		}
	}
}

func TestDigitalSignatures(t *testing.T) {
	const (
		testPfxBase64 = "MIIEcQIBAzCCBDcGCSqGSIb3DQEHAaCCBCgEggQkMIIEIDCCAj8GCSqGSIb3DQEHBqCCAjAwggIsAgEAMIICJQYJKoZIhvcNAQcBMBwGCiqGSIb3DQEMAQYwDgQI4tjRHb+OMLsCAggAgIIB+OAPdXDmh+6qTyjHkumo2euCw4EvRZ8qSha/AAWYespZs8mA9dInLWM33HeDqktHEcZoPf/CCWqQopRA6RPFAYIn9ioR8s3Phd3LmoMPb52SKJMvWjRGRppLyo4gCNZfv37duV8+mKTSyDW1wrtHsZnvLlUHmy8+OcG8zsAAX6YwHTMkafllpRKkB0kmO1boSvHEp5IPsU8u50VpF21OXYNV7D5c4W2O1GrV0a5HD6OyObHJjj+ufPF7nh+qEuPN/b8hm14y+sZPoVSRvwtH+O8VVDxnJWX+y+jGhChLxiYUYRnhBMW6X+cZW9bcpXZIkFdQdPWA1/opOdTguHlXQF1R+JNnUUOtopwX103undyPGl5JGXvLrr6iH2aO1GY1p2Asd1exaQdfwFQynCxlZrKaCc2JBs5Jem5/wWN6rfq+n15tsYvk2gTP+U/icla8wp1NsqqTGOe0dAJNH3kDOwxKVb5gU+fOYbFWI/6iZ3Tdl41W66rE4Gxj937oYJE1KUK3SlxJtL0uK5c3ZN9yMJYdpc9k2HQ1VOssuUKrmpuOcyJhpF4XosHxMyQxPFFVA/TNggb3Dv3cr2Qei+JqF4n4KAqYCY5u0O+y6+R9Ig0L5zCL/n9cWyPyYqqvEH4ICxqUoH05qCJIMdiNlc5w1PYUXKaSRSzK0TCCAdkGCSqGSIb3DQEHAaCCAcoEggHGMIIBwjCCAb4GCyqGSIb3DQEMCgECoIIBhjCCAYIwHAYKKoZIhvcNAQwBAzAOBAgWFTAixF9bPAICCAAEggFgwC4A+R9X2xdbdfz0IKw2f7pe3iJdgLKJPYiUDV2cGfQnM4UuQKu9qIZ3lAzBtQcF09Wy6pwwU63nVHiGZ6y9PunZZ3tIM24I0Ii1Q5PrphvT4z7yXPqI+sv53AhzwpTJ2XHJQRf53PX7V8ujv3k8lfBQ6gYxfFMkrTdZlfiWeoWZSlFMKUzmaRfBFVit5BRUNEgZrySfZxyxULpo+KzQ/b5K0Z69x6Gvj/j21gEkGTEDWhmjECjsPCP+sWDMyB1xOxHimJgmLtSHc7hpdE/xuRBVELxhlFI1lYj3fbWbnMNzeLG+OBaoktbpr9kbsWRM568vLxdV7XZYkaoGEd+SEUTR+Yxyak/DHspkO/o4apjOh24U6GCqfqPl4ucxTMvOiYpobrxPub/sqQPXB0NEsqNPjcYdsT1y1YkYMxO0b1heh8TWat6SYk1dLi1wdV0iGf8LTImqzzUobZNBfrybjzElMCMGCSqGSIb3DQEJFTEWBBRBGCVJ5N72ukaNrJUetg4Rp0/41DAxMCEwCQYFKw4DAhoFAAQU8VT/8VxDX7Sx3p05TO3BNne5YXYECJhmeDAQpwBNAgIIAA=="
		signPngBase64 = "iVBORw0KGgoAAAANSUhEUgAAAGQAAAAyCAIAAAAlV+npAAAAAXNSR0IArs4c6QAAAARnQU1BAACxjwv8YQUAAAAJcEhZcwAADsMAAA7DAcdvqGQAAAT6SURBVGhD7ZptTFtVGIBbyqUrbddALRA/gtuYEzs2J5sRBQPZcEUgAwvBDQxOUZP5ScwSl/jDfzPxx4wfi3M4rYNVAkwWZygy4w/RkoyxzVkZg4nMNBaQkVKgdP3At56TI8y2XPWe23MTnx/AfeHXk/c8vTcX+eLioux/+JGAv0uTQDDQ7xzAF/SRtqz9Pa8XWcp6x+z4mjISPoadg6crW2vhB02Suqu2Iz8zD83pIdXN+mV6bO+pfSpd6KFSbVDlKWkxi7BfkpQFqapuq/cpp4vrklO2ObfvSUa+bMM9+C/oIElZkCrH3Ln7diSFDBPh6/QJ5KvcWtPu6PzzT6ggPVmQqiOD76/dGkzJuY5HQPqEqUHJaf27O56i50tigYdUbTlSsNo4ual8AY+WwHn0tiaf38NZzceqjBV4KhxS2iySqnsfWI1Hy/Frpx597NZAKAj7NTJ1FU+FQ0qyXuzavyxVkXBNzMHXuk01Wfp1aCIgkpH12aV2y3DTzalajuJ62kCve2Pa9rslb+GRoEhDFpypZ754yZAVWFPgxaNInP9uRuHVQrA0Sg0eCYoEZC34FyBVcGcQLVWIa3b15Egi7NTG9HvwSGgkIKux+8CQ92LsVM0M6of75DVr6p7cEn4AogTrsnim6qzNt05ppJQqAtOy/lGq2qo/pZQqAruyZn2zla21PFN1tPyduw134RE12JUFd1VXfQ4+qapf3/B4ThUe0YRRWZ+cb2kdbeaTqg2qzYd2HsQjyrAo68fxn2CteKfKsopbhUeUYU4WpAqe7PinisZjTTSoy4I1gbtKfMEDPqmavpQqZqoIdGW1Ozq3HS0sPr4L9gWPYsInVQmTaQNnboiZKgJFWWAKDtRCwNd7ra+kxbyiL56putAndqoItGQhU5zWb96bsbmQO+f+PrYvnndVo9+qxE8VgYosYsrUoPRlXrmjcMr4cEJsX3Cn7gyOrJiqn/sV4qeKILyspab82ik0zMidARHIl8szjoaED85+dOrXNmZTRRBYVkRTCBCx9ZGwryJL6VJfF377obH7AMupIggpq/liazRTCJ0x7GvMP0R8wamsbquXq718UnW88sO4pIogmCxYkCc+fzYQChYUGyKaQtzki3+qnst+viK7DI/ihJCvwt62H4YDpdKFdr6wGODCLw6i4Xak9n91Q+2/ZY77HVIV4wBCqnqa543qXPvTZxIViXgaJ4Q8hq/k7YP6et0J3e/JuQUdnkYC7ReY4pMqpS8FUhV3U4DwL1nJfkUrF8E7bNDo5cHUqAcQUgUH8ITJGvcDiKDyRjrGZyJ/IFVwrwCpOmR6E4/iDa3X9//RF1OpIgh/U4qoMlZYzcf8Hs7W5OM8ejzlDVOpItCSBfxrX+iu6uNdh+9MycQjNqAoC1jqC04WnsaEnbuqvyPGvxydHrJBv4Iqz/Y9ybL0qJ99AJupItDdLETZBlNXbQc82X19Yl42Hmu/2EwVQQxZQH5m3oq+yAMga6kiiCQLiO0LperlnFdhDfGIPcRo1lJ6x+wlLeZwv3YnyzJwv1CqcnUPflP/JZsHECHeZiH+2i/rvG/UgIaQKniohs9Nlk0BYm8W4vLklSJLqVvhur8wxemadl6WnSw7aVpfjH/NKvGRBSBfrtnwSXwtv/HgjjfQnGXiJgtAvrJS1zKeKkI8ZQHgS5Okvl13G75mmzjLkhIy2R/qB+VUhKQ5zAAAAABJRU5ErkJggg=="
	)

	// Decode Base64 data to byte slices
	certBytes, _ := base64.StdEncoding.DecodeString(testPfxBase64)
	imgBytes, _ := base64.StdEncoding.DecodeString(signPngBase64)
	password := "Pa$$w0rd2023"

	// Setup temporary directory for output files
	tmpDir := t.TempDir()

	// Sub-test 1: Standard PKCS7 Signature
	t.Run("SignPKCS7", func(t *testing.T) {
		pdf, _ := New()
		defer pdf.Close()
		_ = pdf.PageAdd()
		outputPath := fmt.Sprintf("%s/pkcs7_standard.pdf", tmpDir)

		// Applying standard signature on the first page
		err := pdf.SignPKCS7(1, certBytes, password, 100, 100, 200, 100,
			"Standard PKCS7", "Contact Info", "Location Info", true, imgBytes, outputPath)
		if err != nil {
			t.Fatalf("SignPKCS7 failed: %v", err)
		}

		// Check signed status
		pdfSign, _ := Open(outputPath)
		defer pdfSign.Close()
		isSig, _ := pdfSign.IsSigned()
		if !isSig {
			t.Fatalf("IsSigned() is false")
		}

		// Verify signature status
		signs, _ := pdfSign.VerifySigns()
		for _, sign := range signs {
			if !(sign.Status == SignStatusValid) {
				t.Errorf("Signature %s status is not VALID", sign.Name)
			}
		}

		outputPathUnsign := fmt.Sprintf("%s/pkcs7_standard_without_sign.pdf", tmpDir)
		err = pdfSign.RemoveSigns(outputPathUnsign)
		if err != nil {
			t.Fatalf("RemoveSigns failed: %v", err)
		}
		// Check signed status
		pdfUnSign, _ := Open(outputPathUnsign)
		defer pdfUnSign.Close()
		isSigUnSig, _ := pdfUnSign.IsSigned()
		if isSigUnSig {
			t.Fatalf("IsSigned() is false")
		}

	})

	// Sub-test 2: PKCS7 Detached Signature
	t.Run("SignPKCS7Detached", func(t *testing.T) {
		pdf, _ := New()
		defer pdf.Close()
		_ = pdf.PageAdd()
		outputPath := fmt.Sprintf("%s/pkcs7_detached.pdf", tmpDir)

		// Applying detached signature on the first page
		err := pdf.SignPKCS7Detached(1, certBytes, password, 100, 100, 200, 100,
			"Detached PKCS7", "Contact Info", "Location Info", true, imgBytes, outputPath)
		if err != nil {
			t.Fatalf("SignPKCS7Detached failed: %v", err)
		}

		// Check signed status
		pdfSign, _ := Open(outputPath)
		defer pdfSign.Close()
		isSig, _ := pdfSign.IsSigned()
		if !isSig {
			t.Fatalf("IsSigned() is false")
		}

		// Verify signature status
		signs, _ := pdfSign.VerifySigns()
		for _, sign := range signs {
			if !(sign.Status == SignStatusValid) {
				t.Errorf("Signature %s status is not VALID", sign.Name)
			}
		}

		outputPathUnsign := fmt.Sprintf("%s/pkcs7_detached_without_sign.pdf", tmpDir)
		err = pdfSign.RemoveSigns(outputPathUnsign)
		if err != nil {
			t.Fatalf("RemoveSigns failed: %v", err)
		}
		// Check signed status
		pdfUnSign, _ := Open(outputPathUnsign)
		defer pdfUnSign.Close()
		isSigUnSig, _ := pdfUnSign.IsSigned()
		if isSigUnSig {
			t.Fatalf("IsSigned() is false")
		}

	})
}

func TestPdfaCompliance(t *testing.T) {
	filename := fmt.Sprintf("%s/test.pdf", t.TempDir())

	// Create a new PDF
	pdf, err := New()
	if err != nil {
		t.Fatalf("New(): %v", err)
	}

	// Add one page and some text
	if err := pdf.PageAdd(); err != nil {
		t.Fatalf("PageAdd(): %v", err)
	}
	_ = pdf.PageAddText(1, "Sample text for PDF/A test")

	// Save PDF to disk
	if err := pdf.SaveAs(filename); err != nil {
		pdf.Close()
		t.Fatalf("SaveAs(): %v", err)
	}
	pdf.Close()

	// Re-open PDF
	pdf, err = Open(filename)
	if err != nil {
		t.Fatalf("Open(): %v", err)
	}
	defer pdf.Close()

	ok, log, err := pdf.Convert(PDF_A_2A, Delete)
	if err != nil {
		t.Fatalf("Convert PDF/A: %v, log: %s", err, log)
	}
	t.Logf("Convert PDF/A log: %s", log)
	assert_eq(t, ok, true)

	ok, log, err = pdf.Validate(PDF_A_2A)
	if err != nil {
		t.Fatalf("Validate after convert: %v, log: %s", err, log)
	}
	t.Logf("Validate after convert log: %s", log)
	assert_eq(t, ok, true)

	isPdfa, err := pdf.IsPdfaCompliant()
	if err != nil {
		t.Fatalf("IsPdfaCompliant after convert: %v", err)
	}
	t.Logf("PDF/A compliance after convert: %v", isPdfa)
	assert_eq(t, isPdfa, true)

	if err := pdf.RemovePdfaCompliance(); err != nil {
		t.Fatalf("RemovePdfaCompliance(): %v", err)
	}
	t.Logf("PDF/A compliance removed")

	if err := pdf.SaveAs(filename); err != nil {
		t.Fatalf("SaveAs after RemovePdfaCompliance: %v", err)
	}

	isPdfa, err = pdf.IsPdfaCompliant()
	if err != nil {
		t.Fatalf("IsPdfaCompliant after removal: %v", err)
	}
	t.Logf("PDF/A compliance after removal: %v", isPdfa)
	assert_eq(t, isPdfa, false)
}

func TestPdfUaCompliance(t *testing.T) {
	filename := fmt.Sprintf("%s/test.pdf", t.TempDir())

	// Create a new PDF
	pdf, err := New()
	if err != nil {
		t.Fatalf("New(): %v", err)
	}

	// Add one page and some text
	if err := pdf.PageAdd(); err != nil {
		t.Fatalf("PageAdd(): %v", err)
	}
	_ = pdf.PageAddText(1, "Sample text for PDF/UA test")

	// Save PDF to disk
	if err := pdf.SaveAs(filename); err != nil {
		pdf.Close()
		t.Fatalf("SaveAs(): %v", err)
	}
	pdf.Close()

	// Re-open PDF
	pdf, err = Open(filename)
	if err != nil {
		t.Fatalf("Open(): %v", err)
	}
	defer pdf.Close()

	// Initial PDF/UA compliance check
	isPdfua, err := pdf.IsPdfUaCompliant()
	if err != nil {
		t.Fatalf("IsPdfUaCompliant(): %v", err)
	}
	t.Logf("Initial PDF/UA compliance: %v", isPdfua)
	assert_eq(t, isPdfua, false)

	// Validate PDF/UA (expected to fail)
	ok, log, err := pdf.Validate(PDF_UA_1)
	if err != nil {
		t.Logf("Validate PDF/UA returned error (expected): %v", err)
	}
	t.Logf("Validate PDF/UA log: %s", log)
	assert_eq(t, ok, false)

	// Attempt conversion to PDF/UA (will not succeed, just test API call)
	ok, log, err = pdf.Convert(PDF_UA_1, Delete)
	if err != nil {
		t.Logf("Convert PDF/UA returned error (expected): %v", err)
	}
	t.Logf("Convert PDF/UA log: %s", log)
	assert_eq(t, ok, false)

	// Remove PDF/UA compliance (should be safe no-op)
	if err := pdf.RemovePdfUaCompliance(); err != nil {
		t.Fatalf("RemovePdfUaCompliance(): %v", err)
	}
	t.Logf("PDF/UA compliance removed")

	// Check compliance state again
	isPdfua, err = pdf.IsPdfUaCompliant()
	if err != nil {
		t.Fatalf("IsPdfUaCompliant after removal: %v", err)
	}
	t.Logf("PDF/UA compliance after removal: %v", isPdfua)
	assert_eq(t, isPdfua, false)
}

func TestIsLinearized(t *testing.T) {
	// Create a new document
	pdf, err := New()
	if err != nil {
		t.Fatalf("New(): %v", err)
	}
	defer pdf.Close()

	// Add a page and some content
	if err := pdf.PageAdd(); err != nil {
		t.Fatalf("PageAdd(): %v", err)
	}

	if err := pdf.PageAddText(1, "Linearization test content"); err != nil {
		t.Fatalf("PageAddText(): %v", err)
	}

	if err := pdf.Save(); err != nil {
		t.Fatalf("Save(): %v", err)
	}

	// Document should not be linearized initially
	isLinearizedBefore, err := pdf.IsLinearized()
	if err != nil {
		t.Fatalf("IsLinearized(): %v", err)
	}

	assert_eq(t, isLinearizedBefore, false)

	// Optimize document (linearize)
	if err := pdf.Optimize(); err != nil {
		t.Fatalf("Optimize(): %v", err)
	}

	if err := pdf.Save(); err != nil {
		t.Fatalf("Save(): %v", err)
	}

	// Document should be linearized after optimization
	isLinearizedAfter, err := pdf.IsLinearized()
	if err != nil {
		t.Fatalf("IsLinearized(): %v", err)
	}

	assert_eq(t, isLinearizedAfter, true)

	// Additional consistency check
	assert_ne(t, isLinearizedBefore, isLinearizedAfter)
}

func TestMetaInfo(t *testing.T) {
	// Create a new document
	doc, err := New()
	if err != nil {
		t.Fatalf("New(): %v", err)
	}
	defer doc.Close()

	const key = "Author"

	// Initially value should be empty
	value, err := doc.GetMetaInfo(key)
	if err != nil {
		t.Fatalf("GetMetaInfo(): %v", err)
	}
	assert_eq(t, value, "")

	// Set metadata
	err = doc.SetMetaInfo(key, "Aspose")
	if err != nil {
		t.Fatalf("SetMetaInfo(): %v", err)
	}

	// Verify metadata value
	value, err = doc.GetMetaInfo(key)
	if err != nil {
		t.Fatalf("GetMetaInfo(): %v", err)
	}
	assert_eq(t, value, "Aspose")

	// Change metadata value
	err = doc.SetMetaInfo(key, "John Doe")
	if err != nil {
		t.Fatalf("SetMetaInfo(): %v", err)
	}

	value, err = doc.GetMetaInfo(key)
	if err != nil {
		t.Fatalf("GetMetaInfo(): %v", err)
	}
	assert_eq(t, value, "John Doe")
	assert_ne(t, value, "Aspose")

	// Clear all metadata
	err = doc.ClearMetaInfo()
	if err != nil {
		t.Fatalf("ClearMetaInfo(): %v", err)
	}

	// Verify metadata was cleared
	value, err = doc.GetMetaInfo(key)
	if err != nil {
		t.Fatalf("GetMetaInfo(): %v", err)
	}
	assert_eq(t, value, "")
}

func TestReversePages(t *testing.T) {
	// Create a new PDF document
	doc, err := New()
	if err != nil {
		t.Fatalf("New(): %v", err)
	}
	defer doc.Close()

	// Add two pages
	for i := 1; i <= 2; i++ {
		if err := doc.PageAdd(); err != nil {
			t.Fatalf("PageAdd() at index %d: %v", i, err)
		}
	}

	// Add num pages
	if err := doc.AddPageNum(); err != nil {
		t.Fatalf("AddPageNum(): %v", err)
	}

	// Reverse the order of pages
	if err := doc.ReversePages(); err != nil {
		t.Fatalf("ReversePages(): %v", err)
	}

	// Extract text from the entire document
	extracted, err := doc.ExtractText()
	if err != nil {
		t.Fatalf("ExtractText(): %v", err)
	}

	// Expect to see the sequence "21"
	assert_eq(t, strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(extracted, " ", ""), "\n", ""), "\r", ""), "21")
}

func TestReorderPages(t *testing.T) {
	// Create a new PDF document
	doc, err := New()
	if err != nil {
		t.Fatalf("New(): %v", err)
	}
	defer doc.Close()

	// Add two pages
	for i := 1; i <= 2; i++ {
		if err := doc.PageAdd(); err != nil {
			t.Fatalf("PageAdd() at index %d: %v", i, err)
		}
	}

	// Add num pages
	if err := doc.AddPageNum(); err != nil {
		t.Fatalf("AddPageNum(): %v", err)
	}

	// Reorder pages
	if err := doc.ReorderPages(2, 1); err != nil {
		t.Fatalf("ReorderPages(): %v", err)
	}

	// Extract text from the entire document
	extracted, err := doc.ExtractText()
	if err != nil {
		t.Fatalf("ExtractText(): %v", err)
	}

	// Expect to see the sequence "21"
	assert_eq(t, strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(extracted, " ", ""), "\n", ""), "\r", ""), "21")
}

func TestRedactText(t *testing.T) {
	// Create a new empty PDF-document
	doc, err := New()
	if err != nil {
		t.Fatalf("New(): %v", err)
	}
	defer doc.Close()

	// Add a single page
	if err := doc.PageAdd(); err != nil {
		t.Fatalf("PageAdd(): %v", err)
	}

	// Insert some text that contains an identifier we will redact. The identifier follows the pattern "123-45-6789"
	plain := "Employee ID: 123-45-6789 – Name: Alice Johnson"
	if err := doc.PageAddText(1, plain); err != nil {
		t.Fatalf("PageAddText(): %v", err)
	}

	// Persist the changes so the text really exists in the file
	if err := doc.Save(); err != nil {
		t.Fatalf("Save(): %v", err)
	}

	// Redact the identifier using a regular-expression pattern. The pattern matches any sequence like "123-45-6789"
	rePattern := `\d{3}-\d{2}-\d{4}`
	if err := doc.RedactText(rePattern); err != nil {
		t.Fatalf("RedactText(%q): %v", rePattern, err)
	}

	// Save the document after redaction
	if err := doc.Save(); err != nil {
		t.Fatalf("Save() after RedactText: %v", err)
	}

	// Extract the text and verify that the identifier disappeared while the remaining content is still present
	extracted, err := doc.ExtractText()
	if err != nil {
		t.Fatalf("ExtractText(): %v", err)
	}

	// The identifier must not be present
	if strings.Contains(extracted, "123-45-6789") {
		t.Errorf("Extracted text still contains the redacted identifier")
	}

	// The rest of the text must stay unchanged
	if !strings.Contains(extracted, "Name: Alice Johnson") {
		t.Errorf("Extracted text lost non-redacted content")
	}
}

func TestGetFonts(t *testing.T) {
	// Create a new document instance
	doc, err := New()
	if err != nil {
		t.Fatalf("New(): %v", err)
	}
	defer doc.Close()

	// Add a page and some content
	if err := doc.PageAdd(); err != nil {
		t.Fatalf("PageAdd(): %v", err)
	}

	if err := doc.PageAddText(1, "Test content"); err != nil {
		t.Fatalf("PageAddText(): %v", err)
	}

	if err := doc.Save(); err != nil {
		t.Fatalf("Save(): %v", err)
	}

	// Call GetFonts()
	fonts, err := doc.GetFonts()
	if err != nil {
		t.Fatalf("GetFonts(): %v", err)
	}

	fontMap := make(map[string]PdfFont, len(fonts))
	for i, font := range fonts {
		fontMap[font.FontName] = font
		t.Logf("Font[%d]: Name=%q, BaseFont=%q, Decoded=%q, Embedded=%v, Subset=%v, Accessible=%v",
			i, font.FontName, font.BaseFont, font.DecodedFontName,
			font.IsEmbedded, font.IsSubset, font.IsAccessible)
	}

	// Check expected fonts regardless of slice order
	assert_eq(t, fontMap["Helvetica"].FontName, "Helvetica")
	assert_eq(t, fontMap["OpenSansRegular"].FontName, "OpenSansRegular")
}

func TestAbout(t *testing.T) {
	// Create a new document instance
	doc, err := New()
	if err != nil {
		t.Fatalf("New(): %v", err)
	}
	defer doc.Close()

	// Call About()
	info, err := doc.About()
	if err != nil {
		t.Fatalf("About(): %v", err)
	}

	// Validate required fields (basic presence checks)
	if info.Product == "" {
		t.Errorf("Product field is empty")
	}
	if info.Version == "" {
		t.Errorf("Version field is empty")
	}

	// Log full structure
	t.Logf("About result: %+v", info)
}
