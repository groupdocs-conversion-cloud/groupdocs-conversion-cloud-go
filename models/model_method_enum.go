/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

type MethodEnum string

const (
	MethodEnumConvert        MethodEnum = "Convert"
	MethodEnumConvertAndSave MethodEnum = "ConvertAndSave"
)

var methodEnumValues = []string{
	"Convert",
	"ConvertAndSave",
}

// UnmarshalJSON accepts the enum value as a name or as a number (index of the value).
func (e *MethodEnum) UnmarshalJSON(data []byte) error {
	v, err := unmarshalEnum(data, methodEnumValues)
	if err != nil {
		return err
	}
	*e = MethodEnum(v)
	return nil
}
