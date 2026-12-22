package asposepdf

/*
#cgo CFLAGS: -g -Wall
#include <stdlib.h>
#include "extern_c.h"
*/
import "C"

import (
	"encoding/json"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"unsafe"
)

// Document represents a PDF-document.
type Document struct {
	pdf unsafe.Pointer
}

// New creates a new PDF-document.
//
// Example:
//
//		pdf_new, err := New()
//		if err != nil {
//			fmt.Errorf("New(): %v", err)
//		} else {
//	 		// working with new PDF-document
//		}
func New() (*Document, error) {
	runtime.LockOSThread()
	var err *C.char
	doc := C.PDFDocument_New(&err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if doc != nil {
		return &Document{doc}, nil
	} else {
		return &Document{nil}, errors.New(err_str)
	}
}

// Open opens a PDF-document with filename.
//
// Example:
//
//		pdf, err := Open("example.pdf")
//		if err != nil {
//			fmt.Errorf("Open(): %v", err)
//		} else {
//	 		// working with open PDF-document
//		}
func Open(filename string) (*Document, error) {
	runtime.LockOSThread()
	var err *C.char
	_filename := C.CString(filename)
	defer C.free(unsafe.Pointer(_filename))
	doc := C.PDFDocument_Open(_filename, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if doc != nil {
		return &Document{doc}, nil
	} else {
		return &Document{nil}, errors.New(err_str)
	}
}

// OpenWithPassword opens a password-protected PDF-document.

// Example:
//
//		pdf, err := OpenWithPassword("example.pdf", "password")
//		if err != nil {
//			fmt.Errorf("OpenWithPassword(): %v", err)
//		} else {
//	 		// working with open PDF-document
//		}
func OpenWithPassword(filename string, password string) (*Document, error) {
	runtime.LockOSThread()
	var err *C.char
	_filename := C.CString(filename)
	defer C.free(unsafe.Pointer(_filename))
	_password := C.CString(password)
	defer C.free(unsafe.Pointer(_password))
	doc := C.PDFDocument_Open_With_Password(_filename, _password, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if doc != nil {
		return &Document{doc}, nil
	} else {
		return &Document{nil}, errors.New(err_str)
	}
}

// MergeDocuments creates a new PDF-document by merging the provided documents.
//
// Example:
//
//		pdf_merged, err := MergeDocuments([]*Document{pdf1, pdf2})
//		if err != nil {
//			fmt.Errorf("MergeDocuments(): %v", err)
//		} else {
//	 		// working with new merged PDF-document
//		}
func MergeDocuments(documents []*Document) (*Document, error) {
	if len(documents) == 0 {
		return nil, errors.New("MergeDocuments(): no documents to merge")
	}

	// Create a new empty PDF document
	merged, err := New()
	if err != nil {
		return nil, fmt.Errorf("MergeDocuments(): failed to create new document: %w", err)
	}

	// Append each input document to the merged document
	for i, document := range documents {
		if document == nil || document.pdf == nil {
			return nil, fmt.Errorf("MergeDocuments(): document at index %d is nil or invalid", i)
		}
		if err := merged.Append(document); err != nil {
			return nil, fmt.Errorf("MergeDocuments(): failed to append document at index %d: %w", i, err)
		}
	}

	return merged, nil
}

// splitDocument is a helper used by Split and SplitDocument.
// Splits the source document into multiple documents based on the page range string.
//
// Each part of the pagerange string (separated by `;`) defines the page range for a new PDF-document.
func splitDocument(document *Document, pagerange string) ([]*Document, error) {
	if document == nil || document.pdf == nil {
		return nil, errors.New("splitDocument: source document is nil or invalid")
	}

	if pagerange == "" {
		return nil, errors.New("splitDocument: empty page range string")
	}

	parts := strings.Split(pagerange, ";")
	result := make([]*Document, 0, len(parts))

	for i, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil, fmt.Errorf("splitDocument: empty page range at index %d", i)
		}

		newdoc, err := New()
		if err != nil {
			return nil, fmt.Errorf("splitDocument: failed to create new document for range %q: %w", part, err)
		}

		if err := newdoc.AppendPages(document, part); err != nil {
			newdoc.Close()
			return nil, fmt.Errorf("splitDocument: failed to append pages %q: %w", part, err)
		}

		result = append(result, newdoc)
	}

	return result, nil
}

// SplitDocument creates multiple new PDF-documents by extracting pages from the source PDF-document.
//
// Each part of the pagerange string (separated by `;`) defines the page range for a new PDF-document.
//
// Example:
//
//	pdfs, err := asposepdf.SplitDocument(pdf_source, "1-2;3;4-")
//	// pdfs[0] will contain pages 1-2, pdfs[1] page 3, pdfs[2] pages 4 to end.
func SplitDocument(document *Document, pagerange string) ([]*Document, error) {
	return splitDocument(document, pagerange)
}

// splitAtPage is an internal helper used by SplitAtPage and SplitAt.
// Splits the document at the specified page into two new PDF-documents:
// [1..=page] and [page+1..end].
func splitAtPage(document *Document, page int) (*Document, *Document, error) {
	if document == nil || document.pdf == nil {
		return nil, nil, errors.New("splitAtPage: source document is nil or invalid")
	}

	pageCount, err := document.PageCount()
	if err != nil {
		return nil, nil, fmt.Errorf("splitAtPage: failed to get page count: %w", err)
	}

	if page < 1 || page >= int(pageCount) {
		return nil, nil, fmt.Errorf("splitAtPage: page %d is out of valid range (1-%d exclusive)", page, pageCount)
	}

	// Create first document for pages 1 to page
	left, err := New()
	if err != nil {
		return nil, nil, fmt.Errorf("splitAtPage: failed to create first document: %w", err)
	}

	if err := left.AppendPages(document, fmt.Sprintf("1-%d", page)); err != nil {
		left.Close()
		return nil, nil, fmt.Errorf("splitAtPage: failed to append left pages: %w", err)
	}

	// Create second document for pages page+1 to end
	right, err := New()
	if err != nil {
		right.Close()
		return nil, nil, fmt.Errorf("splitAtPage: failed to create second document: %w", err)
	}

	if err := right.AppendPages(document, fmt.Sprintf("%d-", page+1)); err != nil {
		left.Close()
		right.Close()
		return nil, nil, fmt.Errorf("splitAtPage: failed to append right pages: %w", err)
	}

	return left, right, nil
}

// SplitAtPage splits the PDF-document into two new PDF-documents.
// The first document includes pages 1 to 'page' (inclusive).
// The second document includes pages from 'page+1' to the end.
//
// Example:
//
//	left, right, err := SplitAtPage(source, 3)
//	// 'left' contains pages 1-3, 'right' contains pages 4 to end
func SplitAtPage(document *Document, page int) (*Document, *Document, error) {
	return splitAtPage(document, page)
}

// Close releases allocated resources for PDF-document.
//
// Example:
//
//	defer pdf.Close()
func (document *Document) Close() error {
	defer runtime.UnlockOSThread()
	var err *C.char
	C.PDFDocument_Release(document.pdf, &err)
	document.pdf = nil
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// About returns metadata information about the Aspose.PDF for Go via C++.
//
// The metadata is returned as a ProductInfo struct, deserialized from a JSON string.
// It includes product name, version, release date, licensing status, and related details.
//
// See also: product_info.go
//
// Example:
//
//	info, err := pdf.About()
func (document *Document) About() (*ProductInfo, error) {
	var err *C.char
	jsonStr := C.PDFDocument_About(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return nil, errors.New(err_str)
	}
	defer C.c_free_string(jsonStr)
	goJSON := C.GoString(jsonStr)
	var info ProductInfo
	if e := json.Unmarshal([]byte(goJSON), &info); e != nil {
		return nil, e
	}
	return &info, nil
}

// Save saves previously opened PDF-document.
//
// Example:
//
//	err := pdf.Save()
func (document *Document) Save() error {
	var err *C.char
	C.PDFDocument_Save(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// SaveAs saves previously opened PDF-document with new filename.
//
// Example:
//
//	err := pdf.SaveAs("new_filename.pdf")
func (document *Document) SaveAs(filename string) error {
	var err *C.char
	_filename := C.CString(filename)
	defer C.free(unsafe.Pointer(_filename))
	C.PDFDocument_Save_As(document.pdf, _filename, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// SetLicense licenses with filename.
//
// Example:
//
//	err := pdf.SetLicense("Aspose.PDF.Go.lic")
func (document *Document) SetLicense(filename string) error {
	var err *C.char
	_filename := C.CString(filename)
	defer C.free(unsafe.Pointer(_filename))
	C.PDFDocument_set_License(document.pdf, _filename, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// Split creates multiple new PDF-documents by extracting pages from the current PDF-document.
//
// Each part of the pagerange string (separated by `;`) defines the page range for a new PDF-document.
//
// Example:
//
//	pdfs, err := pdf.Split("1-2;3;4-")
//	// pdfs[0] will contain pages 1-2, pdfs[1] page 3, pdfs[2] pages 4 to end.
func (document *Document) Split(pagerange string) ([]*Document, error) {
	return splitDocument(document, pagerange)
}

// SplitAt splits the current PDF-document into two new PDF-documents.
// The first document includes pages 1 to 'page' (inclusive).
// The second document includes pages from 'page+1' to the end.
//
// Example:
//
//	left, right, err := SplitAtPage(source, 3)
//	// 'left' contains pages 1-3, 'right' contains pages 4 to end
func (document *Document) SplitAt(page int) (*Document, *Document, error) {
	return splitAtPage(document, page)
}

// ExtractText returns PDF-document contents as plain text.
//
// Example:
//
//	txt, err := pdf.ExtractText()
func (document *Document) ExtractText() (string, error) {
	var err *C.char
	txt := C.PDFDocument_ExtractText(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return "", errors.New(err_str)
	} else {
		return C.GoString(txt), nil
	}
}

// Optimize optimizes PDF-document content.
//
// Example:
//
//	err := pdf.Optimize()
func (document *Document) Optimize() error {
	var err *C.char
	C.PDFDocument_Optimize(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// OptimizeResource optimizes resources of PDF-document.
//
// Example:
//
//	err := pdf.OptimizeResource()
func (document *Document) OptimizeResource() error {
	var err *C.char
	C.PDFDocument_OptimizeResource(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// OptimizeFileSize optimizes size of PDF-document with image compression quality.
//
// Example:
//
//	err := pdf.OptimizeFileSize(50)
func (document *Document) OptimizeFileSize(imageQuality int32) error {
	var err *C.char
	C.PDFDocument_OptimizeFileSize(document.pdf, C.int(imageQuality), &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// Repair repaires PDF-document.
//
// Example:
//
//	err := pdf.Repair()
func (document *Document) Repair() error {
	var err *C.char
	C.PDFDocument_Repair(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// Grayscale converts PDF-document to black and white.
//
// Example:
//
//	err := pdf.Grayscale()
func (document *Document) Grayscale() error {
	var err *C.char
	C.PDFDocument_Grayscale(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// Flatten flattens PDF-document.
//
// Example:
//
//	err := pdf.Flatten()
func (document *Document) Flatten() error {
	var err *C.char
	C.PDFDocument_Flatten(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// EmbedFonts embeds fonts a PDF-document.
//
// Example:
//
//	err := pdf.EmbedFonts()
func (document *Document) EmbedFonts() error {
	var err *C.char
	C.PDFDocument_EmbedFonts(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// UnembedFonts unembeds fonts a PDF-document.
//
// Example:
//
//	err := pdf.UnembedFonts()
func (document *Document) UnembedFonts() error {
	var err *C.char
	C.PDFDocument_UnembedFonts(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// RemoveAnnotations removes annotations from PDF-document.
//
// Example:
//
//	err := pdf.RemoveAnnotations()
func (document *Document) RemoveAnnotations() error {
	var err *C.char
	C.PDFDocument_RemoveAnnotations(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// RemoveAttachments removes attachments from PDF-document.
//
// Example:
//
//	err := pdf.RemoveAttachments()
func (document *Document) RemoveAttachments() error {
	var err *C.char
	C.PDFDocument_RemoveAttachments(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// RemoveBlankPages removes blank pages from PDF-document.
//
// Example:
//
//	err := pdf.RemoveBlankPages()
func (document *Document) RemoveBlankPages() error {
	var err *C.char
	C.PDFDocument_RemoveBlankPages(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// RemoveBookmarks removes bookmarks from PDF-document.
//
// Example:
//
//	err := pdf.RemoveBookmarks()
func (document *Document) RemoveBookmarks() error {
	var err *C.char
	C.PDFDocument_RemoveBookmarks(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// RemoveHiddenText removes hidden text from PDF-document.
//
// Example:
//
//	err := pdf.RemoveHiddenText()
func (document *Document) RemoveHiddenText() error {
	var err *C.char
	C.PDFDocument_RemoveHiddenText(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// RemoveImages removes images from PDF-document.
//
// Example:
//
//	err := pdf.RemoveImages()
func (document *Document) RemoveImages() error {
	var err *C.char
	C.PDFDocument_RemoveImages(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// RemoveJavaScripts removes java scripts from PDF-document.
//
// Example:
//
//	err := pdf.RemoveJavaScripts()
func (document *Document) RemoveJavaScripts() error {
	var err *C.char
	C.PDFDocument_RemoveJavaScripts(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// RemoveTables removes tables from PDF-document.
//
// Example:
//
//	err := pdf.RemoveTables()
func (document *Document) RemoveTables() error {
	var err *C.char
	C.PDFDocument_RemoveTables(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// RemoveWatermarks removes watermarks from PDF-document.
//
// Example:
//
//	err := pdf.RemoveWatermarks()
func (document *Document) RemoveWatermarks() error {
	var err *C.char
	C.PDFDocument_RemoveWatermarks(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// RemoveTextHeaders removes text headers from PDF-document.
//
// Example:
//
//	err := pdf.RemoveTextHeaders()
func (document *Document) RemoveTextHeaders() error {
	var err *C.char
	C.PDFDocument_RemoveTextHeaders(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// RemoveTextFooters removes text footers from PDF-document.
//
// Example:
//
//	err := pdf.RemoveTextFooters()
func (document *Document) RemoveTextFooters() error {
	var err *C.char
	C.PDFDocument_RemoveTextFooters(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// SetBackground sets PDF-document background color.
//
// Example:
//
//	err := pdf.SetBackground(200, 100, 101)
func (document *Document) SetBackground(r, g, b int32) error {
	var err *C.char
	C.PDFDocument_set_Background(document.pdf, C.int(r), C.int(g), C.int(b), &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// Rotate rotates PDF-document.
//
// Example:
//
//	err := pdf.Rotate(asposepdf.RotationOn180)
func (document *Document) Rotate(rotation int32) error {
	var err *C.char
	C.PDFDocument_Rotate(document.pdf, C.int(rotation), &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// Crop crops pages of a PDF-document.
//
// Example:
//
//	err := pdf.Crop(10)
func (document *Document) Crop(margin float64) error {
	var err *C.char
	C.PDFDocument_Crop(document.pdf, C.double(margin), &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// WordCount returns word count in PDF-document.
//
// Example:
//
//	word_count, err := pdf.WordCount()
func (document *Document) WordCount() (int32, error) {
	var err *C.char
	cnt_int := C.PDFDocument_get_WordCount(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return -1, errors.New(err_str)
	} else {
		return int32(cnt_int), nil
	}
}

// CharacterCount returns character count in PDF-document.
//
// Example:
//
//	character_count, err := pdf.CharacterCount()
func (document *Document) CharacterCount() (int32, error) {
	var err *C.char
	cnt_int := C.PDFDocument_get_CharacterCount(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return -1, errors.New(err_str)
	} else {
		return int32(cnt_int), nil
	}
}

// ReplaceText replaces text in PDF-document.
//
// Example:
//
//	err := pdf.ReplaceText("old text", "new text")
func (document *Document) ReplaceText(findText, replaceText string) error {
	var err *C.char
	_findText := C.CString(findText)
	defer C.free(unsafe.Pointer(_findText))
	_replaceText := C.CString(replaceText)
	defer C.free(unsafe.Pointer(_replaceText))
	C.PDFDocument_ReplaceText(document.pdf, _findText, _replaceText, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// ReplaceFont replaces font in a PDF-document.
//
// Example:
//
//	err := pdf.ReplaceFont("Times", "Helvetica-Bold")
func (document *Document) ReplaceFont(findFontName, replaceFontName string) error {
	var err *C.char
	_findFontName := C.CString(findFontName)
	defer C.free(unsafe.Pointer(_findFontName))
	_replaceFontName := C.CString(replaceFontName)
	defer C.free(unsafe.Pointer(_replaceFontName))
	C.PDFDocument_ReplaceFont(document.pdf, _findFontName, _replaceFontName, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// AddPageNum adds page number to a PDF-document.
//
// Example:
//
//	err := pdf.AddPageNum()
func (document *Document) AddPageNum() error {
	var err *C.char
	C.PDFDocument_AddPageNum(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// AddTextHeader adds text in Header of a PDF-document.
//
// Example:
//
//	err := pdf.AddTextHeader("Aspose")
func (document *Document) AddTextHeader(header string) error {
	var err *C.char
	_header := C.CString(header)
	defer C.free(unsafe.Pointer(_header))
	C.PDFDocument_AddTextHeader(document.pdf, _header, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// AddTextFooter adds text in Footer of a PDF-document.
//
// Example:
//
//	err := pdf.AddTextFooter("Footer")
func (document *Document) AddTextFooter(footer string) error {
	var err *C.char
	_footer := C.CString(footer)
	defer C.free(unsafe.Pointer(_footer))
	C.PDFDocument_AddTextFooter(document.pdf, _footer, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// AddWatermark adds watermark to PDF-document.
//
// Example:
//
//	err := pdf.AddWatermark("Watermark", "Arial", 16, "#010101", 100, 100, 45, true, 0.5)
func (document *Document) AddWatermark(text string, fontName string, fontSize float64, foregroundColor string, xPosition int32, yPosition int32, rotation int32, isBackground bool, opacity float64) error {
	var err *C.char
	_text := C.CString(text)
	defer C.free(unsafe.Pointer(_text))
	_fontName := C.CString(fontName)
	defer C.free(unsafe.Pointer(_fontName))
	_foregroundColor := C.CString(foregroundColor)
	defer C.free(unsafe.Pointer(_foregroundColor))
	_isBackground := 0
	if isBackground {
		_isBackground = 1
	}
	C.PDFDocument_AddWatermark(document.pdf, _text, _fontName, C.double(fontSize), _foregroundColor, C.int(xPosition), C.int(yPosition), C.int(rotation), C.int(_isBackground), C.double(opacity), &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// SaveDocX saves previously opened PDF-document as DocX-document with filename.
//
// Example:
//
//	err := pdf.SaveDocX("filename.docx")
func (document *Document) SaveDocX(filename string) error {
	var err *C.char
	_filename := C.CString(filename)
	defer C.free(unsafe.Pointer(_filename))
	C.PDFDocument_Save_DocX(document.pdf, _filename, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// SaveDocXEnhanced saves previously opened PDF-document as Enhanced Recognition Mode DocX-document with filename.
//
// Example:
//
//	err := pdf.SaveDocXEnhanced("filename.docx")
func (document *Document) SaveDocXEnhanced(filename string) error {
	var err *C.char
	_filename := C.CString(filename)
	defer C.free(unsafe.Pointer(_filename))
	C.PDFDocument_Save_DocXEnhanced(document.pdf, _filename, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// SaveDoc saves previously opened PDF-document as Doc-document with filename.
//
// Example:
//
//	err := pdf.SaveDoc("filename.doc")
func (document *Document) SaveDoc(filename string) error {
	var err *C.char
	_filename := C.CString(filename)
	defer C.free(unsafe.Pointer(_filename))
	C.PDFDocument_Save_Doc(document.pdf, _filename, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// SaveXlsX saves previously opened PDF-document as XlsX-document with filename.
//
// Example:
//
//	err := pdf.SaveXlsX("filename.xlsx")
func (document *Document) SaveXlsX(filename string) error {
	var err *C.char
	_filename := C.CString(filename)
	defer C.free(unsafe.Pointer(_filename))
	C.PDFDocument_Save_XlsX(document.pdf, _filename, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// SavePptX saves previously opened PDF-document as PptX-document with filename.
//
// Example:
//
//	err := pdf.SavePptX("filename.pptx")
func (document *Document) SavePptX(filename string) error {
	var err *C.char
	_filename := C.CString(filename)
	defer C.free(unsafe.Pointer(_filename))
	C.PDFDocument_Save_PptX(document.pdf, _filename, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// SaveXps saves previously opened PDF-document as Xps-document with filename.
//
// Example:
//
//	err := pdf.SaveXps("filename.xps")
func (document *Document) SaveXps(filename string) error {
	var err *C.char
	_filename := C.CString(filename)
	defer C.free(unsafe.Pointer(_filename))
	C.PDFDocument_Save_Xps(document.pdf, _filename, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// SaveTxt saves previously opened PDF-document as Txt-document with filename.
//
// Example:
//
//	err := pdf.SaveTxt("filename.txt")
func (document *Document) SaveTxt(filename string) error {
	var err *C.char
	_filename := C.CString(filename)
	defer C.free(unsafe.Pointer(_filename))
	C.PDFDocument_Save_Txt(document.pdf, _filename, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// SaveEpub saves previously opened PDF-document as Epub-document with filename.
//
// Example:
//
//	err := pdf.SaveEpub("filename.epub")
func (document *Document) SaveEpub(filename string) error {
	var err *C.char
	_filename := C.CString(filename)
	defer C.free(unsafe.Pointer(_filename))
	C.PDFDocument_Save_Epub(document.pdf, _filename, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// SaveTeX saves previously opened PDF-document as TeX-document with filename.
//
// Example:
//
//	err := pdf.SaveTeX("filename.tex")
func (document *Document) SaveTeX(filename string) error {
	var err *C.char
	_filename := C.CString(filename)
	defer C.free(unsafe.Pointer(_filename))
	C.PDFDocument_Save_TeX(document.pdf, _filename, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// SaveMarkdown saves previously opened PDF-document as Markdown-document with filename.
//
// Example:
//
//	err := pdf.SaveMarkdown("filename.md")
func (document *Document) SaveMarkdown(filename string) error {
	var err *C.char
	_filename := C.CString(filename)
	defer C.free(unsafe.Pointer(_filename))
	C.PDFDocument_Save_Markdown(document.pdf, _filename, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// SaveBooklet saves previously opened PDF-document as booklet PDF-document with filename.
//
// Example:
//
//	err := pdf.SaveBooklet("filename.pdf")
func (document *Document) SaveBooklet(filename string) error {
	var err *C.char
	_filename := C.CString(filename)
	defer C.free(unsafe.Pointer(_filename))
	C.PDFDocument_Save_Booklet(document.pdf, _filename, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// SaveNUp saves previously opened PDF-document as N-Up PDF-document with filename.
//
// Example:
//
//	err := pdf.SaveNUp("filename.pdf", 2, 2)
func (document *Document) SaveNUp(filename string, columns int32, rows int32) error {
	var err *C.char
	_filename := C.CString(filename)
	defer C.free(unsafe.Pointer(_filename))
	C.PDFDocument_Save_NUp(document.pdf, _filename, C.int(columns), C.int(rows), &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// SaveTiff saves previously opened PDF-document as Tiff-document with filename.
//
// Example:
//
//	err := pdf.SaveTiff("filename.tiff")
func (document *Document) SaveTiff(filename string, resolution_dpi ...int32) error {
	var err *C.char
	_filename := C.CString(filename)
	_resolution_dpi := C.int(100)
	defer C.free(unsafe.Pointer(_filename))
	if len(resolution_dpi) > 0 {
		_resolution_dpi = C.int(resolution_dpi[0])
	}
	C.PDFDocument_Save_Tiff(document.pdf, _resolution_dpi, _filename, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// SaveSvgZip saves previously opened PDF-document as SVG-archive with filename.
//
// Example:
//
//	err := pdf.SaveSvgZip("filename.zip")
func (document *Document) SaveSvgZip(filename string) error {
	var err *C.char
	_filename := C.CString(filename)
	defer C.free(unsafe.Pointer(_filename))
	C.PDFDocument_Save_SvgZip(document.pdf, _filename, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// ExportFdf exports from previously opened PDF-document with AcroForm to FDF-document with filename.
//
// Example:
//
//	err := pdf.ExportFdf("filename.fdf")
func (document *Document) ExportFdf(filename string) error {
	var err *C.char
	_filename := C.CString(filename)
	defer C.free(unsafe.Pointer(_filename))
	C.PDFDocument_Export_Fdf(document.pdf, _filename, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// ExportXfdf exports from previously opened PDF-document with AcroForm to XFDF-document with filename.
//
// Example:
//
//	err := pdf.ExportXfdf("filename.xfdf")
func (document *Document) ExportXfdf(filename string) error {
	var err *C.char
	_filename := C.CString(filename)
	defer C.free(unsafe.Pointer(_filename))
	C.PDFDocument_Export_Xfdf(document.pdf, _filename, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// ExportXml exports from previously opened PDF-document with AcroForm to XML-document with filename.
//
// Example:
//
//	err := pdf.ExportXml("filename.xml")
func (document *Document) ExportXml(filename string) error {
	var err *C.char
	_filename := C.CString(filename)
	defer C.free(unsafe.Pointer(_filename))
	C.PDFDocument_Export_Xml(document.pdf, _filename, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// Append appends pages from another PDF-document.
//
// Example:
//
//	err := pdf.Append(anotherdoc)
func (document *Document) Append(anotherdocument *Document) error {
	var err *C.char
	C.PDFDocument_Append(document.pdf, anotherdocument.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// AppendPages appends selected pages from another PDF-document.
//
// Example:
//
//	err := pdf.AppendPages(anotherdoc, "-2,4,6-8,10-")
func (document *Document) AppendPages(anotherdocument *Document, pagerange string) error {
	var err *C.char
	_pagerange := C.CString(pagerange)
	defer C.free(unsafe.Pointer(_pagerange))
	C.PDFDocument_AppendPages(document.pdf, anotherdocument.pdf, _pagerange, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// Bytes returns the contents of the PDF-document as a byte slice.
//
// Example:
//
//	bytes, err := pdf.Bytes()
func (document *Document) Bytes() ([]byte, error) {
	var err *C.char
	var buf *C.uchar
	var size C.int

	C.PDFDocument_Save_Memory(document.pdf, &buf, &size, &err)
	defer C.c_free_string(err)

	err_str := C.GoString(err)
	if err_str != "" || buf == nil || size == 0 {
		return nil, fmt.Errorf("failed to get PDF bytes: %s", err_str)
	}

	defer C.c_free_buffer(unsafe.Pointer(buf))
	return C.GoBytes(unsafe.Pointer(buf), size), nil
}

// Encrypt encrypts PDF-document.
//
// Example:
//
//	err := pdf.Encrypt("userpassword", "ownerpassword", asposepdf.PrintDocument | asposepdf.ModifyContent | asposepdf.FillForm, asposepdf.AESx128, true)
func (document *Document) Encrypt(userPassword string, ownerPassword string, permissions Permissions, cryptoAlgorithm CryptoAlgorithm, usePdf20 bool) error {
	var err *C.char
	_userPassword := C.CString(userPassword)
	defer C.free(unsafe.Pointer(_userPassword))
	_ownerPassword := C.CString(ownerPassword)
	defer C.free(unsafe.Pointer(_ownerPassword))
	_usePdf20 := 0
	if usePdf20 {
		_usePdf20 = 1
	}
	C.PDFDocument_Encrypt(document.pdf, _userPassword, _ownerPassword, C.int(permissions), C.int(cryptoAlgorithm), C.int(_usePdf20), &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// Decrypt decrypts PDF-document.
//
// Example:
//
//	err := pdf.Decrypt()
func (document *Document) Decrypt() error {
	var err *C.char
	C.PDFDocument_Decrypt(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// SetPermissions sets permissions for PDF-document.
//
// Example:
//
//	err := pdf.SetPermissions("userpassword", "ownerpassword", asposepdf.PrintDocument | asposepdf.ModifyContent | asposepdf.FillForm)
func (document *Document) SetPermissions(userPassword string, ownerPassword string, permissions Permissions) error {
	var err *C.char
	_userPassword := C.CString(userPassword)
	defer C.free(unsafe.Pointer(_userPassword))
	_ownerPassword := C.CString(ownerPassword)
	defer C.free(unsafe.Pointer(_ownerPassword))
	C.PDFDocument_set_Permissions(document.pdf, _userPassword, _ownerPassword, C.int(permissions), &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// GetPermissions gets current permissions of PDF-document.
//
// Example:
//
//	permissions, err := pdf.GetPermissions()
func (document *Document) GetPermissions() (Permissions, error) {
	var err *C.char
	permissions_int := C.PDFDocument_get_Permissions(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return -1, errors.New(err_str)
	} else {
		return Permissions(permissions_int), nil
	}
}

// IsEncrypted gets encrypted status of PDF-document.
//
// Example:
//
//	encrypted, err := pdf.IsEncrypted()
func (document *Document) IsEncrypted() (bool, error) {
	var err *C.char
	encrypted_int := C.PDFDocument_is_Encrypted(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return false, errors.New(err_str)
	} else {
		return encrypted_int != 0, nil
	}
}

// IsSigned gets signed status of PDF-document.
//
// Example:
//
//	signed, err := pdf.IsSigned()
func (document *Document) IsSigned() (bool, error) {
	var err *C.char
	signed_int := C.PDFDocument_is_Signed(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return false, errors.New(err_str)
	} else {
		return signed_int != 0, nil
	}
}

// SignPKCS7 signs a PDF-document using PKCS#7 digital signatures.
//
// Example:
//
//	err := pdf.SignPKCS7(1, certBytes, "password123", 100, 100, 50, 150, "Approved", "John Doe", "London", true, imgBytes, "filename_Signed.pdf")
func (document *Document) SignPKCS7(num int32, signData []byte, pswSign string, setXIndent, setYIndent, setHeight, setWidth int32, reason, contact, location string, isVisible bool, appearanceData []byte, filename string) error {
	var err *C.char

	_filename := C.CString(filename)
	defer C.free(unsafe.Pointer(_filename))

	_pswSign := C.CString(pswSign)
	defer C.free(unsafe.Pointer(_pswSign))

	_reason := C.CString(reason)
	defer C.free(unsafe.Pointer(_reason))

	_contact := C.CString(contact)
	defer C.free(unsafe.Pointer(_contact))

	_location := C.CString(location)
	defer C.free(unsafe.Pointer(_location))

	var _signDataPtr *C.uint8_t
	if len(signData) > 0 {
		_signDataPtr = (*C.uint8_t)(unsafe.Pointer(&signData[0]))
	}

	var _appearanceDataPtr *C.uint8_t
	if len(appearanceData) > 0 {
		_appearanceDataPtr = (*C.uint8_t)(unsafe.Pointer(&appearanceData[0]))
	}

	_isVisible := 0
	if isVisible {
		_isVisible = 1
	}

	C.PDFDocument_SignPKCS7(document.pdf, C.int(num), _signDataPtr, C.int(len(signData)), _pswSign, C.int(setXIndent), C.int(setYIndent), C.int(setHeight), C.int(setWidth), _reason, _contact, _location, C.int(_isVisible), _appearanceDataPtr, C.int(len(appearanceData)), _filename, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// SignPKCS7Detached signs a PDF-document using PKCS#7 Detached digital signatures.
//
// Example:
//
//	err := pdf.SignPKCS7Detached(1, certBytes, "password123", 100, 100, 50, 150, "Approved", "John Doe", "London", true, imgBytes, "filename_Signed_Detached.pdf")
func (document *Document) SignPKCS7Detached(num int32, signData []byte, pswSign string, setXIndent, setYIndent, setHeight, setWidth int32, reason, contact, location string, isVisible bool, appearanceData []byte, filename string) error {
	var err *C.char

	_filename := C.CString(filename)
	defer C.free(unsafe.Pointer(_filename))

	_pswSign := C.CString(pswSign)
	defer C.free(unsafe.Pointer(_pswSign))

	_reason := C.CString(reason)
	defer C.free(unsafe.Pointer(_reason))

	_contact := C.CString(contact)
	defer C.free(unsafe.Pointer(_contact))

	_location := C.CString(location)
	defer C.free(unsafe.Pointer(_location))

	var _signDataPtr *C.uint8_t
	if len(signData) > 0 {
		_signDataPtr = (*C.uint8_t)(unsafe.Pointer(&signData[0]))
	}

	var _appearanceDataPtr *C.uint8_t
	if len(appearanceData) > 0 {
		_appearanceDataPtr = (*C.uint8_t)(unsafe.Pointer(&appearanceData[0]))
	}

	_isVisible := 0
	if isVisible {
		_isVisible = 1
	}

	C.PDFDocument_SignPKCS7Detached(document.pdf, C.int(num), _signDataPtr, C.int(len(signData)), _pswSign, C.int(setXIndent), C.int(setYIndent), C.int(setHeight), C.int(setWidth), _reason, _contact, _location, C.int(_isVisible), _appearanceDataPtr, C.int(len(appearanceData)), _filename, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// RemoveSigns removes signs from PDF-document.
//
// Example:
//
//	err := pdf.RemoveSigns("filename_without_signs.pdf")
func (document *Document) RemoveSigns(filename string) error {
	var err *C.char
	_filename := C.CString(filename)
	defer C.free(unsafe.Pointer(_filename))
	C.PDFDocument_RemoveSigns(document.pdf, _filename, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// VerifySigns verifies signs from PDF-document.
//
// The signature statuses are returned as a slice of PdfSignStatus structs, deserialized from a JSON string.
// Each struct includes the signature's name and status.
//
// See also: pdf_sign_status.go and def.go
//
// Example:
//
//	signs, err := pdf.VerifySigns()
func (document *Document) VerifySigns() ([]PdfSignStatus, error) {
	var err *C.char
	signs := C.PDFDocument_VerifySigns(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return nil, errors.New(err_str)
	}
	if signs == nil {
		return nil, errors.New("VerifySigns: unexpected null result")
	}
	json_str := C.GoString(signs)
	C.c_free_string(signs)
	var signsStatus []PdfSignStatus
	if jerr := json.Unmarshal([]byte(json_str), &signsStatus); jerr != nil {
		return nil, fmt.Errorf("VerifySigns: failed to parse JSON: %w", jerr)
	}
	return signsStatus, nil
}

// IsPdfaCompliant gets is a PDF-document PDF/A compliant.
//
// Example:
//
//	compliant, err := pdf.IsPdfaCompliant()
func (document *Document) IsPdfaCompliant() (bool, error) {
	var err *C.char
	compliant_int := C.PDFDocument_is_PdfaCompliant(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return false, errors.New(err_str)
	} else {
		return compliant_int != 0, nil
	}
}

// IsPdfUaCompliant gets is a PDF-document PDF/UA compliant.
//
// Example:
//
//	compliant, err := pdf.IsPdfUaCompliant()
func (document *Document) IsPdfUaCompliant() (bool, error) {
	var err *C.char
	compliant_int := C.PDFDocument_is_PdfUaCompliant(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return false, errors.New(err_str)
	} else {
		return compliant_int != 0, nil
	}
}

// RemovePdfaCompliance removes PDF/A compliance from a PDF-document.
//
// Example:
//
//	err := pdf.RemovePdfaCompliance()
func (document *Document) RemovePdfaCompliance() error {
	var err *C.char
	C.PDFDocument_RemovePdfaCompliance(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// RemovePdfUaCompliance removes PDF/UA compliance from a PDF-document.
//
// Example:
//
//	err := pdf.RemovePdfUaCompliance()
func (document *Document) RemovePdfUaCompliance() error {
	var err *C.char
	C.PDFDocument_RemovePdfUaCompliance(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// Validate validates a PDF-document for compliance with the PDF format.
//
// Example:
//
//	ok, log, err := pdf.Validate(asposepdf.PDF_A_1B)
func (document *Document) Validate(pdfFormat PdfFormat) (bool, string, error) {
	var err *C.char
	var outputLog *C.char
	valid := C.PDFDocument_Validate(document.pdf, &outputLog, C.int(pdfFormat), &err)

	logStr := C.GoString(outputLog)
	C.c_free_string(outputLog)

	errStr := C.GoString(err)
	C.c_free_string(err)

	if errStr != ERR_OK {
		return false, logStr, errors.New(errStr)
	}

	return valid != 0, logStr, nil
}

// Convert converts a PDF-document into a PDF-document with the specified PDF format.
//
// Example:
//
//	ok, log, err := pdf.Convert(asposepdf.PDF_A_1B, asposepdf.Delete)
func (document *Document) Convert(pdfFormat PdfFormat, action ConvertErrorAction) (bool, string, error) {
	var err *C.char
	var outputLog *C.char

	success := C.PDFDocument_Convert(document.pdf, &outputLog, C.int(pdfFormat), C.int(action), &err)

	logStr := C.GoString(outputLog)
	C.c_free_string(outputLog)

	errStr := C.GoString(err)
	C.c_free_string(err)

	if errStr != ERR_OK {
		return false, logStr, errors.New(errStr)
	}

	return success != 0, logStr, nil
}

// IsLinearized gets a value indicating whether document is linearized.
//
// Example:
//
//	compliant, err := pdf.IsLinearized()
func (document *Document) IsLinearized() (bool, error) {
	var err *C.char
	linearized_int := C.PDFDocument_is_Linearized(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return false, errors.New(err_str)
	} else {
		return linearized_int != 0, nil
	}
}

// GetMetaInfo gets meta information value of PDF-document.
//
// Example:
//
//	value, err := pdf.GetMetaInfo("Author")
func (document *Document) GetMetaInfo(key string) (string, error) {
	var err *C.char
	_key := C.CString(key)
	defer C.free(unsafe.Pointer(_key))
	_value := C.PDFDocument_get_MetaInfo(document.pdf, _key, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return "", errors.New(err_str)
	} else {
		return C.GoString(_value), nil
	}
}

// SetMetaInfo sets meta information value of PDF-document.
//
// Example:
//
//	err := pdf.SetMetaInfo("Author", "Aspose")
func (document *Document) SetMetaInfo(key, value string) error {
	var err *C.char
	_key := C.CString(key)
	defer C.free(unsafe.Pointer(_key))
	_value := C.CString(value)
	defer C.free(unsafe.Pointer(_value))
	C.PDFDocument_set_MetaInfo(document.pdf, _key, _value, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// ClearMetaInfo clears all meta information values of PDF-document.
//
// Example:
//
//	err := pdf.ClearMetaInfo()
func (document *Document) ClearMetaInfo() error {
	var err *C.char
	C.PDFDocument_ClearMetaInfo(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// ReversePages reverses the order of pages in PDF-document.
//
// Example:
//
//	err := pdf.ReversePages()
func (document *Document) ReversePages() error {
	var err *C.char
	C.PDFDocument_ReversePages(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// ReorderPages reorders pages in PDF-document.
//
// Example:
//
//	err := pdf.ReorderPages(3, 2, 1)
func (document *Document) ReorderPages(numPages ...int) error {
	var err *C.char

	if len(numPages) == 0 {
		return nil
	}

	cPages := make([]C.int32_t, len(numPages))
	for i, v := range numPages {
		cPages[i] = C.int32_t(v)
	}

	numPagesPtr := (*C.int32_t)(unsafe.Pointer(&cPages[0]))
	pagesArrayLen := C.int32_t(len(numPages))

	C.PDFDocument_ReorderPages(document.pdf, numPagesPtr, pagesArrayLen, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// RedactText redacts permanently and blacks out sensitive text in PDF-document.
//
// Example:
//
//	err := pdf.RedactText("Aspose")
func (document *Document) RedactText(searchPattern string) error {
	var err *C.char
	_searchPattern := C.CString(searchPattern)
	defer C.free(unsafe.Pointer(_searchPattern))
	C.PDFDocument_RedactText(document.pdf, _searchPattern, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// AddStamp adds stamp to PDF-document.
//
// Example:
//
//	err := pdf.AddStamp("Stamp", imageBytes, true, 100, 100, 50, 50, asposepdf.RotationOn180, 0.5)
func (document *Document) AddStamp(alternativeText string, imageData []byte, isBackground bool, xIndent int32, yIndent int32, height int32, width int32, rotation int32, opacity float64) error {
	var err *C.char
	_alternativeText := C.CString(alternativeText)
	defer C.free(unsafe.Pointer(_alternativeText))
	var _imageDataPtr *C.uint8_t
	if len(imageData) > 0 {
		_imageDataPtr = (*C.uint8_t)(unsafe.Pointer(&imageData[0]))
	}
	_isBackground := 0
	if isBackground {
		_isBackground = 1
	}
	C.PDFDocument_AddStamp(document.pdf, _alternativeText, _imageDataPtr, C.int(len(imageData)), C.int(_isBackground), C.int(xIndent), C.int(yIndent), C.int(height), C.int(width), C.int(rotation), C.double(opacity), &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// GetFonts returns list fonts' names from a PDF-document.
//
// The fonts are returned as a slice of PdfFont structs, deserialized from a JSON string.
// Each struct includes the font's properties such as base font, name, and embedding status.
//
// See also: pdf_font.go
//
// Example:
//
//	fonts, err := pdf.GetFonts()
func (document *Document) GetFonts() ([]PdfFont, error) {
	var err *C.char
	fonts := C.PDFDocument_GetFonts(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return nil, errors.New(err_str)
	}
	if fonts == nil {
		return nil, errors.New("GetFonts: unexpected null result")
	}
	json_str := C.GoString(fonts)
	C.c_free_string(fonts)
	var pdfFonts []PdfFont
	if jerr := json.Unmarshal([]byte(json_str), &pdfFonts); jerr != nil {
		return nil, fmt.Errorf("GetFonts: failed to parse JSON: %w", jerr)
	}
	return pdfFonts, nil
}

// PageCount returns page count in PDF-document.
//
// Example:
//
//	page_count, err := pdf.PageCount()
func (document *Document) PageCount() (int32, error) {
	var err *C.char
	cnt_int := C.PDFDocument_Page_get_Count(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return -1, errors.New(err_str)
	} else {
		return int32(cnt_int), nil
	}
}

// PageAdd adds new page in PDF-document.
//
// Example:
//
//	err := pdf.PageAdd()
func (document *Document) PageAdd() error {
	var err *C.char
	C.PDFDocument_Page_Add(document.pdf, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// PageInsert inserts new page at the specified position in PDF-document.
//
// Example:
//
//	err := pdf.PageInsert(1)
func (document *Document) PageInsert(num int32) error {
	var err *C.char
	C.PDFDocument_Page_Insert(document.pdf, C.int(num), &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// PageDelete deletes specified page in PDF-document.
//
// Example:
//
//	err := pdf.PageDelete(1)
func (document *Document) PageDelete(num int32) error {
	var err *C.char
	C.PDFDocument_Page_Delete(document.pdf, C.int(num), &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// PageToJpg saves the specified page as Jpg-image file.
//
// Example:
//
//	err := pdf.PageToJpg(1, 300, "page_num_1_with_300_dpi.jpg")
func (document *Document) PageToJpg(num int32, resolution_dpi int32, filename string) error {
	var err *C.char
	_filename := C.CString(filename)
	defer C.free(unsafe.Pointer(_filename))
	C.PDFDocument_Page_to_Jpg(document.pdf, C.int(num), C.int(resolution_dpi), _filename, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// PageToPng saves the specified page as Png-image file.
//
// Example:
//
//	err := pdf.PageToPng(1, 100, "page_num_1_with_100_dpi.png")
func (document *Document) PageToPng(num int32, resolution_dpi int32, filename string) error {
	var err *C.char
	_filename := C.CString(filename)
	defer C.free(unsafe.Pointer(_filename))
	C.PDFDocument_Page_to_Png(document.pdf, C.int(num), C.int(resolution_dpi), _filename, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// PageToBmp saves the specified page as Bmp-image file.
//
// Example:
//
//	err := pdf.PageToBmp(1, 100, "page_num_1_with_100_dpi.bmp")
func (document *Document) PageToBmp(num int32, resolution_dpi int32, filename string) error {
	var err *C.char
	_filename := C.CString(filename)
	defer C.free(unsafe.Pointer(_filename))
	C.PDFDocument_Page_to_Bmp(document.pdf, C.int(num), C.int(resolution_dpi), _filename, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// PageToTiff saves the specified page as Tiff-image file.
//
// Example:
//
//	err := pdf.PageToTiff(1, 100, "page_num_1_with_100_dpi.tiff")
func (document *Document) PageToTiff(num int32, resolution_dpi int32, filename string) error {
	var err *C.char
	_filename := C.CString(filename)
	defer C.free(unsafe.Pointer(_filename))
	C.PDFDocument_Page_to_Tiff(document.pdf, C.int(num), C.int(resolution_dpi), _filename, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// PageToDICOM saves the specified page as DICOM-image file.
//
// Example:
//
//	err := pdf.PageToDICOM(1, 100, "page_num_1_with_100_dpi.dcm")
func (document *Document) PageToDICOM(num int32, resolution_dpi int32, filename string) error {
	var err *C.char
	_filename := C.CString(filename)
	defer C.free(unsafe.Pointer(_filename))
	C.PDFDocument_Page_to_DICOM(document.pdf, C.int(num), C.int(resolution_dpi), _filename, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// PageToSvg saves the specified page as Svg-image file.
//
// Example:
//
//	err := pdf.PageToSvg(1, "page_num_1.svg")
func (document *Document) PageToSvg(num int32, filename string) error {
	var err *C.char
	_filename := C.CString(filename)
	defer C.free(unsafe.Pointer(_filename))
	C.PDFDocument_Page_to_Svg(document.pdf, C.int(num), _filename, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// PageToPdf saves the specified page as Pdf-file.
//
// Example:
//
//	err := pdf.PageToPdf(1, "page_num_1.pdf")
func (document *Document) PageToPdf(num int32, filename string) error {
	var err *C.char
	_filename := C.CString(filename)
	defer C.free(unsafe.Pointer(_filename))
	C.PDFDocument_Page_to_Pdf(document.pdf, C.int(num), _filename, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// PageGrayscale converts page to black and white.
//
// Example:
//
//	err := pdf.PageGrayscale(1)
func (document *Document) PageGrayscale(num int32) error {
	var err *C.char
	C.PDFDocument_Page_Grayscale(document.pdf, C.int(num), &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// PageRotate rotates page.
//
// Example:
//
//	err := pdf.PageRotate(1, asposepdf.RotationOn180)
func (document *Document) PageRotate(num int32, rotation int32) error {
	var err *C.char
	C.PDFDocument_Page_Rotate(document.pdf, C.int(num), C.int(rotation), &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// PageCrop crops page.
//
// Example:
//
//	err := pdf.PageCrop(1, 11.5)
func (document *Document) PageCrop(num int32, margin float64) error {
	var err *C.char
	C.PDFDocument_Page_Crop(document.pdf, C.int(num), C.double(margin), &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// PageReplaceText replaces text on page.
//
// Example:
//
//	err := pdf.PageReplaceText(1, "old text", "new text")
func (document *Document) PageReplaceText(num int32, findText, replaceText string) error {
	var err *C.char
	_findText := C.CString(findText)
	defer C.free(unsafe.Pointer(_findText))
	_replaceText := C.CString(replaceText)
	defer C.free(unsafe.Pointer(_replaceText))
	C.PDFDocument_Page_ReplaceText(document.pdf, C.int(num), _findText, _replaceText, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// PageReplaceFont replaces font in page.
//
// Example:
//
//	err := pdf.PageReplaceFont(1, "Courier", "Times")
func (document *Document) PageReplaceFont(num int32, findFontName, replaceFontName string) error {
	var err *C.char
	_findFontName := C.CString(findFontName)
	defer C.free(unsafe.Pointer(_findFontName))
	_replaceFontName := C.CString(replaceFontName)
	defer C.free(unsafe.Pointer(_replaceFontName))
	C.PDFDocument_Page_ReplaceFont(document.pdf, C.int(num), _findFontName, _replaceFontName, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// PageAddText adds text on page.
//
// Example:
//
//	err := pdf.PageAddText(1, "text on the first page")
func (document *Document) PageAddText(num int32, addText string) error {
	var err *C.char
	_addText := C.CString(addText)
	defer C.free(unsafe.Pointer(_addText))
	C.PDFDocument_Page_AddText(document.pdf, C.int(num), _addText, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// PageLayers gets layers' names on page.
//
// Example:
//
//	layers, err := pdf.PageLayers(1)
func (document *Document) PageLayers(num int32) ([]string, error) {
	var err *C.char
	layers := C.PDFDocument_Page_Layers(document.pdf, C.int(num), &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return nil, errors.New(err_str)
	}
	if layers == nil {
		return nil, errors.New("PageLayers: unexpected null result")
	}
	json_str := C.GoString(layers)
	C.c_free_string(layers)
	var parsed struct {
		Layers []string `json:"Layers"`
	}
	if jerr := json.Unmarshal([]byte(json_str), &parsed); jerr != nil {
		return nil, fmt.Errorf("PageLayers: failed to parse JSON: %w", jerr)
	}
	return parsed.Layers, nil
}

// PageMergeLayers merges all layers on the page into a single layer with the specified new layer name.
//
// Example:
//
//	err := pdf.PageMergeLayers(1, "NewLayerName")
func (document *Document) PageMergeLayers(num int32, newLayerName string) error {
	var err *C.char
	_newLayerName := C.CString(newLayerName)
	defer C.free(unsafe.Pointer(_newLayerName))
	C.PDFDocument_Page_MergeLayers(document.pdf, C.int(num), _newLayerName, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// PageSetSize sets size of page.
//
// Example:
//
//	err := pdf.PageSetSize(1, asposepdf.PageSizeA4)
func (document *Document) PageSetSize(num int32, pageSize int32) error {
	var err *C.char
	C.PDFDocument_Page_set_Size(document.pdf, C.int(num), C.int(pageSize), &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// PageWordCount returns word count on specified page in PDF-document.
//
// Example:
//
//	word_count, err := pdf.PageWordCount(1)
func (document *Document) PageWordCount(num int32) (int32, error) {
	var err *C.char
	cnt_int := C.PDFDocument_Page_get_WordCount(document.pdf, C.int(num), &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return -1, errors.New(err_str)
	} else {
		return int32(cnt_int), nil
	}
}

// PageCharacterCount returns character count on specified page in PDF-document.
//
// Example:
//
//	character_count, err := pdf.PageCharacterCount(1)
func (document *Document) PageCharacterCount(num int32) (int32, error) {
	var err *C.char
	cnt_int := C.PDFDocument_Page_get_CharacterCount(document.pdf, C.int(num), &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return -1, errors.New(err_str)
	} else {
		return int32(cnt_int), nil
	}
}

// PageIsBlank returns page is blank in PDF-document.
//
// Example:
//
//	is_blank, err := pdf.PageIsBlank(1)
func (document *Document) PageIsBlank(num int32) (bool, error) {
	var err *C.char
	is_blank_int := C.PDFDocument_Page_is_Blank(document.pdf, C.int(num), &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return false, errors.New(err_str)
	} else {
		return is_blank_int != 0, nil
	}
}

// PageAddPageNum adds page number on page.
//
// Example:
//
//	err := pdf.PageAddPageNum(1)
func (document *Document) PageAddPageNum(num int32) error {
	var err *C.char
	C.PDFDocument_Page_AddPageNum(document.pdf, C.int(num), &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// PageAddTextHeader adds text in page header
//
// Example:
//
//	err := pdf.PageAddTextHeader(1, "Aspose")
func (document *Document) PageAddTextHeader(num int32, header string) error {
	var err *C.char
	_header := C.CString(header)
	defer C.free(unsafe.Pointer(_header))
	C.PDFDocument_Page_AddTextHeader(document.pdf, C.int(num), _header, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// PageAddTextFooter adds text in page footer
//
// Example:
//
//	err := pdf.PageAddTextFooter(1, "Footer")
func (document *Document) PageAddTextFooter(num int32, footer string) error {
	var err *C.char
	_footer := C.CString(footer)
	defer C.free(unsafe.Pointer(_footer))
	C.PDFDocument_Page_AddTextFooter(document.pdf, C.int(num), _footer, &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// PageAddWatermark adds watermark on page.
//
// Example:
//
//	err := pdf.PageAddWatermark(1, "Watermark", "Arial", 16, "#010101", 100, 100, 45, true, 0.5)
func (document *Document) PageAddWatermark(num int32, text string, fontName string, fontSize float64, foregroundColor string, xPosition int32, yPosition int32, rotation int32, isBackground bool, opacity float64) error {
	var err *C.char
	_text := C.CString(text)
	defer C.free(unsafe.Pointer(_text))
	_fontName := C.CString(fontName)
	defer C.free(unsafe.Pointer(_fontName))
	_foregroundColor := C.CString(foregroundColor)
	defer C.free(unsafe.Pointer(_foregroundColor))
	_isBackground := 0
	if isBackground {
		_isBackground = 1
	}
	C.PDFDocument_Page_AddWatermark(document.pdf, C.int(num), _text, _fontName, C.double(fontSize), _foregroundColor, C.int(xPosition), C.int(yPosition), C.int(rotation), C.int(_isBackground), C.double(opacity), &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// PageRemoveAnnotations removes annotations in page.
//
// Example:
//
//	err := pdf.PageRemoveAnnotations(1)
func (document *Document) PageRemoveAnnotations(num int32) error {
	var err *C.char
	C.PDFDocument_Page_RemoveAnnotations(document.pdf, C.int(num), &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// PageRemoveHiddenText removes hidden text in page.
//
// Example:
//
//	err := pdf.PageRemoveHiddenText(1)
func (document *Document) PageRemoveHiddenText(num int32) error {
	var err *C.char
	C.PDFDocument_Page_RemoveHiddenText(document.pdf, C.int(num), &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// PageRemoveImages removes images in page.
//
// Example:
//
//	err := pdf.PageRemoveImages(1)
func (document *Document) PageRemoveImages(num int32) error {
	var err *C.char
	C.PDFDocument_Page_RemoveImages(document.pdf, C.int(num), &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// PageRemoveTables removes tables in page.
//
// Example:
//
//	err := pdf.PageRemoveTables(1)
func (document *Document) PageRemoveTables(num int32) error {
	var err *C.char
	C.PDFDocument_Page_RemoveTables(document.pdf, C.int(num), &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// PageRemoveWatermarks removes watermarks in page.
//
// Example:
//
//	err := pdf.PageRemoveWatermarks(1)
func (document *Document) PageRemoveWatermarks(num int32) error {
	var err *C.char
	C.PDFDocument_Page_RemoveWatermarks(document.pdf, C.int(num), &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// PageRemoveTextHeaders removes text headers in page.
//
// Example:
//
//	err := pdf.PageRemoveTextHeaders(1)
func (document *Document) PageRemoveTextHeaders(num int32) error {
	var err *C.char
	C.PDFDocument_Page_RemoveTextHeaders(document.pdf, C.int(num), &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// PageRemoveTextFooters removes text footers in page.
//
// Example:
//
//	err := pdf.PageRemoveTextFooters(1)
func (document *Document) PageRemoveTextFooters(num int32) error {
	var err *C.char
	C.PDFDocument_Page_RemoveTextFooters(document.pdf, C.int(num), &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}

// PageAddStamp adds stamp on page.
//
// Example:
//
//	err := pdf.PageAddStamp(1, "PageStamp", imageBytes, true, 100, 100, 50, 50, asposepdf.RotationOn90, 0.5)
func (document *Document) PageAddStamp(num int32, alternativeText string, imageData []byte, isBackground bool, xIndent int32, yIndent int32, height int32, width int32, rotation int32, opacity float64) error {
	var err *C.char
	_alternativeText := C.CString(alternativeText)
	defer C.free(unsafe.Pointer(_alternativeText))
	var _imageDataPtr *C.uint8_t
	if len(imageData) > 0 {
		_imageDataPtr = (*C.uint8_t)(unsafe.Pointer(&imageData[0]))
	}
	_isBackground := 0
	if isBackground {
		_isBackground = 1
	}
	C.PDFDocument_Page_AddStamp(document.pdf, C.int(num), _alternativeText, _imageDataPtr, C.int(len(imageData)), C.int(_isBackground), C.int(xIndent), C.int(yIndent), C.int(height), C.int(width), C.int(rotation), C.double(opacity), &err)
	err_str := C.GoString(err)
	C.c_free_string(err)
	if err_str != ERR_OK {
		return errors.New(err_str)
	} else {
		return nil
	}
}
