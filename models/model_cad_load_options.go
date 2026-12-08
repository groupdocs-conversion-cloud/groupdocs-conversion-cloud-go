/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

// Options for loading CAD documents
type CadLoadOptions struct {
	// The format of input file, ("docx", for example). This field must be filled with correct input file format
	// when using ConvertDirect method, which accept input file as binary stream, and,
	// because of that, API can correctly handle LoadOptions.
	// In regular conversion, the input file format taken from the input file name and this field ignored.
	Format string `json:"Format,omitempty"`
	// Render specific CAD layouts
	LayoutNames []string `json:"LayoutNames,omitempty"`
	// Which drawing spaces are converted: Both (default), Model or Layouts. Ignored when
	// LayoutNames is set. A scope that selects none of the drawing's sheets fails the request.
	LayoutScope LayoutScopeEnum `json:"LayoutScope,omitempty"`
	// A type of drawing.
	DrawType DrawTypeEnum `json:"DrawType,omitempty"`
	// A foreground color.
	DrawColor string `json:"DrawColor,omitempty"`
	// A background color.
	BackgroundColor string `json:"BackgroundColor,omitempty"`
}
