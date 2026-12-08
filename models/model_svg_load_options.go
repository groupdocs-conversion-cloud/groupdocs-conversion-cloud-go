/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

// Options for loading SVG and SVGZ documents
type SvgLoadOptions struct {
	// The format of input file, ("docx", for example). This field must be filled with correct input file format
	// when using ConvertDirect method, which accept input file as binary stream, and,
	// because of that, API can correctly handle LoadOptions.
	// In regular conversion, the input file format taken from the input file name and this field ignored.
	Format string `json:"Format,omitempty"`
	// Minimum width of the rendered image when converting to raster formats. Default: 800
	MinimumWidth *int32 `json:"MinimumWidth,omitempty"`
	// Minimum height of the rendered image when converting to raster formats. Default: 600
	MinimumHeight *int32 `json:"MinimumHeight,omitempty"`
	// Crop the SVG bounding box to the content bounds before conversion. Default: false
	CropToContentBounds *bool `json:"CropToContentBounds,omitempty"`
	// If true, external resources referenced by the document are not loaded. Local files are
	// never loaded, and remote resources only from public addresses. Default: true
	SkipExternalResources *bool `json:"SkipExternalResources,omitempty"`
}
