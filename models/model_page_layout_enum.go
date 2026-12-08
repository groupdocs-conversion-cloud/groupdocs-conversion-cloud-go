/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

type PageLayoutEnum string

const (
	PageLayoutEnumDefault        PageLayoutEnum = "Default"
	PageLayoutEnumSinglePage     PageLayoutEnum = "SinglePage"
	PageLayoutEnumOneColumn      PageLayoutEnum = "OneColumn"
	PageLayoutEnumTwoColumnLeft  PageLayoutEnum = "TwoColumnLeft"
	PageLayoutEnumTwoColumnRight PageLayoutEnum = "TwoColumnRight"
	PageLayoutEnumTwoPageLeft    PageLayoutEnum = "TwoPageLeft"
	PageLayoutEnumTwoPageRight   PageLayoutEnum = "TwoPageRight"
)

var pageLayoutEnumValues = []string{
	"Default",
	"SinglePage",
	"OneColumn",
	"TwoColumnLeft",
	"TwoColumnRight",
	"TwoPageLeft",
	"TwoPageRight",
}

// UnmarshalJSON accepts the enum value as a name or as a number (index of the value).
func (e *PageLayoutEnum) UnmarshalJSON(data []byte) error {
	v, err := unmarshalEnum(data, pageLayoutEnumValues)
	if err != nil {
		return err
	}
	*e = PageLayoutEnum(v)
	return nil
}
