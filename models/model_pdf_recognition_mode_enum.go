/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

type PdfRecognitionModeEnum string

const (
	PdfRecognitionModeEnumTextbox PdfRecognitionModeEnum = "Textbox"
	PdfRecognitionModeEnumFlow    PdfRecognitionModeEnum = "Flow"
)

var pdfRecognitionModeEnumValues = []string{
	"Textbox",
	"Flow",
}

// UnmarshalJSON accepts the enum value as a name or as a number (index of the value).
func (e *PdfRecognitionModeEnum) UnmarshalJSON(data []byte) error {
	v, err := unmarshalEnum(data, pdfRecognitionModeEnumValues)
	if err != nil {
		return err
	}
	*e = PdfRecognitionModeEnum(v)
	return nil
}
