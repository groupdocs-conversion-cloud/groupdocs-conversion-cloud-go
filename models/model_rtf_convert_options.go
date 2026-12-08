/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

// Rtf convert options
type RtfConvertOptions struct {
	// Specifies whether the keywords for "old readers" are written to RTF or not.
	// This can significantly affect the size of the RTF document. Default is False.
	ExportImagesForOldReaders *bool `json:"ExportImagesForOldReaders,omitempty"`
}
