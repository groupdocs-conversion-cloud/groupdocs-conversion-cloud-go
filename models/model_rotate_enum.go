/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

type RotateEnum string

const (
	RotateEnumNone  RotateEnum = "None"
	RotateEnumOn90  RotateEnum = "On90"
	RotateEnumOn180 RotateEnum = "On180"
	RotateEnumOn270 RotateEnum = "On270"
)

var rotateEnumValues = []string{
	"None",
	"On90",
	"On180",
	"On270",
}

// UnmarshalJSON accepts the enum value as a name or as a number (index of the value).
func (e *RotateEnum) UnmarshalJSON(data []byte) error {
	v, err := unmarshalEnum(data, rotateEnumValues)
	if err != nil {
		return err
	}
	*e = RotateEnum(v)
	return nil
}
