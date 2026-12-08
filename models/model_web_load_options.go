/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

// Html document load options
type WebLoadOptions struct {
	// The format of input file, ("docx", for example). This field must be filled with correct input file format
	// when using ConvertDirect method, which accept input file as binary stream, and,
	// because of that, API can correctly handle LoadOptions.
	// In regular conversion, the input file format taken from the input file name and this field ignored.
	Format string `json:"Format,omitempty"`
	// Enable or disable generation of page numbering in converted document. Default: false
	PageNumbering *bool `json:"PageNumbering,omitempty"`
	// The base path/url for the html
	BasePath string `json:"BasePath,omitempty"`
	// Get or sets the encoding to be used when loading the web document. If the property
	// is null the encoding will be determined from document character set attribute
	Encoding string `json:"Encoding,omitempty"`
	// If true, external resources (remote URLs) referenced by the document are not loaded.
	// Default: true in GroupDocs Cloud, false in the self-hosted service. Local files are never
	// loaded, and remote resources only from public addresses.
	SkipExternalResources *bool `json:"SkipExternalResources,omitempty"`
	// Use pdf for the conversion. Default: false
	UsePdf *bool `json:"UsePdf,omitempty"`
	// Controls how HTML content is rendered. Default: AbsolutePositioning
	RenderingMode HtmlRenderingModeEnum `json:"RenderingMode,omitempty"`
	Zoom          *int32                `json:"Zoom,omitempty"`
	// Specifies the page layout options when loading web documents
	PageLayout     ScaleLayoutEnum `json:"PageLayout,omitempty"`
	CustomCssStyle string          `json:"CustomCssStyle,omitempty"`
}
