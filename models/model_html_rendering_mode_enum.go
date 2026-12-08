/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

type HtmlRenderingModeEnum string

const (
	HtmlRenderingModeEnumFlow                HtmlRenderingModeEnum = "Flow"
	HtmlRenderingModeEnumAbsolutePositioning HtmlRenderingModeEnum = "AbsolutePositioning"
)

var htmlRenderingModeEnumValues = []string{
	"Flow",
	"AbsolutePositioning",
}

// UnmarshalJSON accepts the enum value as a name or as a number (index of the value).
func (e *HtmlRenderingModeEnum) UnmarshalJSON(data []byte) error {
	v, err := unmarshalEnum(data, htmlRenderingModeEnumValues)
	if err != nil {
		return err
	}
	*e = HtmlRenderingModeEnum(v)
	return nil
}
