/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

// Options for conversion to DocLang: bare DocLang markup (dclg) or a DocLang archive with
// pictures (dclx). DocLang describes the document structure and text for LLM and RAG pipelines.
// Watermarks are not supported.
type DocLangConvertOptions struct {
	// Start conversion from FromPage page
	FromPage *int32 `json:"FromPage,omitempty"`
	// Number of pages to convert
	PagesCount *int32 `json:"PagesCount,omitempty"`
	// Convert specific pages. The list contains the page indexes of the pages to be converted
	Pages []int32 `json:"Pages,omitempty"`
	// Watermark specific options
	WatermarkOptions *WatermarkOptions `json:"WatermarkOptions,omitempty"`
	// Write where each element is on its page. Default: true
	IncludeLocations *bool `json:"IncludeLocations,omitempty"`
	// Add a picture of every page to the archive. Only for dclx: requesting page pictures with
	// dclg fails the request. Default: false
	IncludePageImages *bool `json:"IncludePageImages,omitempty"`
}
