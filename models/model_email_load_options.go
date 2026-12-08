/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

// Options for loading Email documents
type EmailLoadOptions struct {
	// The format of input file, ("docx", for example). This field must be filled with correct input file format
	// when using ConvertDirect method, which accept input file as binary stream, and,
	// because of that, API can correctly handle LoadOptions.
	// In regular conversion, the input file format taken from the input file name and this field ignored.
	Format string `json:"Format,omitempty"`
	// Defines whether need to keep original date header string in mail message when
	// saving or not (Default value is true)
	PreserveOriginalDate *bool `json:"PreserveOriginalDate,omitempty"`
	// The mapping between email message field and field text representation
	FieldLabels []FieldLabel `json:"FieldLabels,omitempty"`
	// Gets or sets the Coordinated Universal Time (UTC) offset for the message dates.
	// This property defines the time zone difference, between the localtime and UTC.
	TimeZoneOffset string `json:"TimeZoneOffset,omitempty"`
	// Option to display or hide sent date/time in the header. Default: true.
	DisplaySent *bool `json:"DisplaySent,omitempty"`
	// Option to display or hide subject in the header. Default: true.
	DisplaySubject *bool `json:"DisplaySubject,omitempty"`
	// Option to display or hide attachments in the header. Default: true.
	DisplayAttachments    *bool `json:"DisplayAttachments,omitempty"`
	DisplayEmailAddresses *bool `json:"DisplayEmailAddresses,omitempty"`
	// Option to display or hide "Bcc" email address. Default: false
	DisplayBccEmailAddress *bool `json:"DisplayBccEmailAddress,omitempty"`
	// Option to display or hide "Cc" email address. Default: false
	DisplayCcEmailAddress *bool `json:"DisplayCcEmailAddress,omitempty"`
	// Option to display or hide "to" email address. Default: true
	DisplayToEmailAddress *bool `json:"DisplayToEmailAddress,omitempty"`
	// Option to display or hide "from" email address. Default: true
	DisplayFromEmailAddress *bool `json:"DisplayFromEmailAddress,omitempty"`
	// Option to display or hide the email header. Default: true
	DisplayHeader *bool `json:"DisplayHeader,omitempty"`
	// Default font for Email document. The following font will be used if a font is missing.
	DefaultFont string `json:"DefaultFont,omitempty"`
	// List of font substitutes.
	FontSubstitutes map[string]string `json:"FontSubstitutes,omitempty"`
	// When converting an EML, EMLX or MSG message to PDF, merges the message body and its
	// attachments into one PDF with a bookmark per part. Attachments that cannot be converted
	// to PDF are skipped. Only PDF is supported as the target format when enabled.
	// Default: false
	MergeAttachments *bool `json:"MergeAttachments,omitempty"`
	// Specifies the page layout of the message body. ScaleToPageWidth shrinks wide content,
	// such as wide tables, to fit the page instead of clipping it. Default: None
	PageLayout ScaleLayoutEnum `json:"PageLayout,omitempty"`
}
