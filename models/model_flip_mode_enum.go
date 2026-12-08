/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

type FlipModeEnum string

const (
	FlipModeEnumNone   FlipModeEnum = "None"
	FlipModeEnumFlipX  FlipModeEnum = "FlipX"
	FlipModeEnumFlipY  FlipModeEnum = "FlipY"
	FlipModeEnumFlipXY FlipModeEnum = "FlipXY"
)

var flipModeEnumValues = []string{
	"None",
	"FlipX",
	"FlipY",
	"FlipXY",
}

// UnmarshalJSON accepts the enum value as a name or as a number (index of the value).
func (e *FlipModeEnum) UnmarshalJSON(data []byte) error {
	v, err := unmarshalEnum(data, flipModeEnumValues)
	if err != nil {
		return err
	}
	*e = FlipModeEnum(v)
	return nil
}
