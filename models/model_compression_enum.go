/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

type CompressionEnum string

const (
	CompressionEnumLzw    CompressionEnum = "Lzw"
	CompressionEnumNone   CompressionEnum = "None"
	CompressionEnumCcitt3 CompressionEnum = "Ccitt3"
	CompressionEnumCcitt4 CompressionEnum = "Ccitt4"
	CompressionEnumRle    CompressionEnum = "Rle"
)

var compressionEnumValues = []string{
	"Lzw",
	"None",
	"Ccitt3",
	"Ccitt4",
	"Rle",
}

// UnmarshalJSON accepts the enum value as a name or as a number (index of the value).
func (e *CompressionEnum) UnmarshalJSON(data []byte) error {
	v, err := unmarshalEnum(data, compressionEnumValues)
	if err != nil {
		return err
	}
	*e = CompressionEnum(v)
	return nil
}
