/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

type ScaleLayoutEnum string

const (
	ScaleLayoutEnumNone              ScaleLayoutEnum = "None"
	ScaleLayoutEnumScaleToPageWidth  ScaleLayoutEnum = "ScaleToPageWidth"
	ScaleLayoutEnumScaleToPageHeight ScaleLayoutEnum = "ScaleToPageHeight"
)

var scaleLayoutEnumValues = []string{
	"None",
	"ScaleToPageWidth",
	"ScaleToPageHeight",
}

// UnmarshalJSON accepts the enum value as a name or as a number (index of the value).
func (e *ScaleLayoutEnum) UnmarshalJSON(data []byte) error {
	v, err := unmarshalEnum(data, scaleLayoutEnumValues)
	if err != nil {
		return err
	}
	*e = ScaleLayoutEnum(v)
	return nil
}
