package asposepdf

// PdfFont contains information about a font in PDF-document.
type PdfFont struct {
	BaseFont        string `json:"base_font"`         // BaseFont value of PDF font object (PostScript name)
	DecodedFontName string `json:"decoded_font_name"` // decoded font name in a readable form
	FontName        string `json:"font_name"`         // font name of the Font object
	IsAccessible    bool   `json:"is_accessible"`     // indicates whether the font is installed in the system
	IsEmbedded      bool   `json:"is_embedded"`       // indicates whether the font is embedded
	IsSubset        bool   `json:"is_subset"`         // indicates whether the font is a subset
}
