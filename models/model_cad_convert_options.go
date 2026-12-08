/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

// Options for to Cad conversion
type CadConvertOptions struct {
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
	// Page size
	PageSize PageSizeEnum `json:"PageSize,omitempty"`
}
