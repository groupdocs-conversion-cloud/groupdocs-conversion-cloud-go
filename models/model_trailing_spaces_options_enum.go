/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

type TrailingSpacesOptionsEnum string

const (
	TrailingSpacesOptionsEnumPreserve TrailingSpacesOptionsEnum = "Preserve"
	TrailingSpacesOptionsEnumTrim     TrailingSpacesOptionsEnum = "Trim"
)

var trailingSpacesOptionsEnumValues = []string{
	"Preserve",
	"Trim",
}

// UnmarshalJSON accepts the enum value as a name or as a number (index of the value).
func (e *TrailingSpacesOptionsEnum) UnmarshalJSON(data []byte) error {
	v, err := unmarshalEnum(data, trailingSpacesOptionsEnumValues)
	if err != nil {
		return err
	}
	*e = TrailingSpacesOptionsEnum(v)
	return nil
}
