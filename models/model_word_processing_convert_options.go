/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

// Options for to word processing conversion
type WordProcessingConvertOptions struct {
	// Start conversion from FromPage page
	FromPage *int32 `json:"FromPage,omitempty"`
	// Number of pages to convert
	PagesCount *int32 `json:"PagesCount,omitempty"`
	// Convert specific pages. The list contains the page indexes of the pages to be converted
	Pages []int32 `json:"Pages,omitempty"`
	// Watermark specific options
	WatermarkOptions *WatermarkOptions `json:"WatermarkOptions,omitempty"`
	// Desired page width after conversion
	Width *int32 `json:"Width,omitempty"`
	// Desired page height after conversion
	Height *int32 `json:"Height,omitempty"`
	// Desired page DPI after conversion. The default resolution is: 96dpi
	Dpi *int32 `json:"Dpi,omitempty"`
	// Set this property if you want to protect the converted document with a password
	Password string `json:"Password,omitempty"`
	// Specifies the zoom level in percentage. Default is 100.
	// Default zoom is supported till Microsoft Word 2010. Starting from Microsoft Word 2013 default zoom is no longer set to document, instead it appears to use the zoom factor of the last document that was opened.
	Zoom *int32 `json:"Zoom,omitempty"`
	// Recognition mode when converting from PDF, including web documents loaded with UsePdf.
	// Textbox keeps the original look and graphics; Flow produces a more editable document.
	// If omitted, Textbox is used, but a request without any ConvertOptions uses Flow.
	// Set it explicitly to get the same result either way.
	PdfRecognitionMode PdfRecognitionModeEnum `json:"PdfRecognitionMode,omitempty"`
	// Page size
	PageSize PageSizeEnum `json:"PageSize,omitempty"`
	// Specifies page orientation
	PageOrientation PageOrientationEnum `json:"PageOrientation,omitempty"`
	// RTF specific convert options
	RtfOptions *RtfConvertOptions `json:"RtfOptions,omitempty"`
	// Markdown specific convert options
	MarkdownOptions *MarkdownConvertOptions `json:"MarkdownOptions,omitempty"`
}
