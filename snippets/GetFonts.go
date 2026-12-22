package main

import (
	"fmt"
	"github.com/aspose-pdf/aspose-pdf-go-cpp"
	"log"
)

func main() {
	// Open(filename string) opens a PDF-document with filename
	pdf, err := asposepdf.Open("sample.pdf")
	if err != nil {
		log.Fatal(err)
	}
	// Close() releases allocated resources for PDF-document
	defer pdf.Close()

	// GetFonts() returns list fonts' names from a PDF-document
	fonts, err := pdf.GetFonts()
	if err != nil {
		log.Fatal(err)
	}

	// Print font information
	for i, f := range fonts {
		fmt.Printf("Font #%d:\n", i+1)
		fmt.Printf("  Font Name:         %s\n", f.FontName)
		fmt.Printf("  Base Font:         %s\n", f.BaseFont)
		fmt.Printf("  Decoded Font Name: %s\n", f.DecodedFontName)
		fmt.Printf("  Is Embedded:       %t\n", f.IsEmbedded)
		fmt.Printf("  Is Subset:         %t\n", f.IsSubset)
		fmt.Printf("  Is Accessible:     %t\n", f.IsAccessible)
	}
}
