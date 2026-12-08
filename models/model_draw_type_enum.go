/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

type DrawTypeEnum string

const (
	DrawTypeEnumUseDrawColor   DrawTypeEnum = "UseDrawColor"
	DrawTypeEnumUseObjectColor DrawTypeEnum = "UseObjectColor"
)

var drawTypeEnumValues = []string{
	"UseDrawColor",
	"UseObjectColor",
}

// UnmarshalJSON accepts the enum value as a name or as a number (index of the value).
func (e *DrawTypeEnum) UnmarshalJSON(data []byte) error {
	v, err := unmarshalEnum(data, drawTypeEnumValues)
	if err != nil {
		return err
	}
	*e = DrawTypeEnum(v)
	return nil
}
