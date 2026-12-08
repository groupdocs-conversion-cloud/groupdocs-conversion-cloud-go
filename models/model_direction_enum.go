/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

type DirectionEnum string

const (
	DirectionEnumL2R DirectionEnum = "L2R"
	DirectionEnumR2L DirectionEnum = "R2L"
)

var directionEnumValues = []string{
	"L2R",
	"R2L",
}

// UnmarshalJSON accepts the enum value as a name or as a number (index of the value).
func (e *DirectionEnum) UnmarshalJSON(data []byte) error {
	v, err := unmarshalEnum(data, directionEnumValues)
	if err != nil {
		return err
	}
	*e = DirectionEnum(v)
	return nil
}
