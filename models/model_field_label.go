/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

// Represents field label
type FieldLabel struct {
	// The field name
	Field FieldEnum `json:"Field,omitempty"`
	// The label e.g. "Sender"
	Label string `json:"Label,omitempty"`
}
