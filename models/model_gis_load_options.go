/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

// Options for loading Gis documents
type GisLoadOptions struct {
	// The format of input file, ("docx", for example). This field must be filled with correct input file format
	// when using ConvertDirect method, which accept input file as binary stream, and,
	// because of that, API can correctly handle LoadOptions.
	// In regular conversion, the input file format taken from the input file name and this field ignored.
	Format string `json:"Format,omitempty"`
	// Page width for converting GIS document. Default is 1000.
	Width *int32 `json:"Width,omitempty"`
	// Page height for converting GIS document. Default is 1000.
	Height *int32 `json:"Height,omitempty"`
}
