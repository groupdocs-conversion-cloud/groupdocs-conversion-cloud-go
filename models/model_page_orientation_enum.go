/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

type PageOrientationEnum string

const (
	PageOrientationEnumDefault   PageOrientationEnum = "Default"
	PageOrientationEnumLandscape PageOrientationEnum = "Landscape"
	PageOrientationEnumPortrait  PageOrientationEnum = "Portrait"
)

var pageOrientationEnumValues = []string{
	"Default",
	"Landscape",
	"Portrait",
}

// UnmarshalJSON accepts the enum value as a name or as a number (index of the value).
func (e *PageOrientationEnum) UnmarshalJSON(data []byte) error {
	v, err := unmarshalEnum(data, pageOrientationEnumValues)
	if err != nil {
		return err
	}
	*e = PageOrientationEnum(v)
	return nil
}
