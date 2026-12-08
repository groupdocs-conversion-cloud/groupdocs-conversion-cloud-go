/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

// Jpg convert options
type JpgConvertOptions struct {
	// Desired image quality when converting to Jpeg. The value must be between 0 and 100. The default value is 100.
	Quality *int32 `json:"Quality,omitempty"`
}
