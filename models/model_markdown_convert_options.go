/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

// Markdown convert options
type MarkdownConvertOptions struct {
	// If true, images are embedded in the Markdown as base64 data URIs. If false, each image is
	// returned or stored as a separate file next to the Markdown file, named
	// "<document name>-image<N>.<type>", for example "report-image1.png", and the Markdown links to it by that name.
	// Default: true
	ExportImagesAsBase64 *bool `json:"ExportImagesAsBase64,omitempty"`
}
