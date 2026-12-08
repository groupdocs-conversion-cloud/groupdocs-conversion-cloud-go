/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

type CompressionMethodEnum string

const (
	CompressionMethodEnumRaw                  CompressionMethodEnum = "Raw"
	CompressionMethodEnumRle                  CompressionMethodEnum = "Rle"
	CompressionMethodEnumZipWithoutPrediction CompressionMethodEnum = "ZipWithoutPrediction"
	CompressionMethodEnumZipWithPrediction    CompressionMethodEnum = "ZipWithPrediction"
)

var compressionMethodEnumValues = []string{
	"Raw",
	"Rle",
	"ZipWithoutPrediction",
	"ZipWithPrediction",
}

// UnmarshalJSON accepts the enum value as a name or as a number (index of the value).
func (e *CompressionMethodEnum) UnmarshalJSON(data []byte) error {
	v, err := unmarshalEnum(data, compressionMethodEnumValues)
	if err != nil {
		return err
	}
	*e = CompressionMethodEnum(v)
	return nil
}
