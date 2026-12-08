/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

type ColorModeEnum string

const (
	ColorModeEnumBitmap       ColorModeEnum = "Bitmap"
	ColorModeEnumGrayscale    ColorModeEnum = "Grayscale"
	ColorModeEnumIndexed      ColorModeEnum = "Indexed"
	ColorModeEnumRgb          ColorModeEnum = "Rgb"
	ColorModeEnumCmyk         ColorModeEnum = "Cmyk"
	ColorModeEnumMultichannel ColorModeEnum = "Multichannel"
	ColorModeEnumDuotone      ColorModeEnum = "Duotone"
	ColorModeEnumLab          ColorModeEnum = "Lab"
)

var colorModeEnumValues = []string{
	"Bitmap",
	"Grayscale",
	"Indexed",
	"Rgb",
	"Cmyk",
	"Multichannel",
	"Duotone",
	"Lab",
}

// UnmarshalJSON accepts the enum value as a name or as a number (index of the value).
func (e *ColorModeEnum) UnmarshalJSON(data []byte) error {
	v, err := unmarshalEnum(data, colorModeEnumValues)
	if err != nil {
		return err
	}
	*e = ColorModeEnum(v)
	return nil
}
