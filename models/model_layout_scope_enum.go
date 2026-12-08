/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

type LayoutScopeEnum string

const (
	LayoutScopeEnumBoth    LayoutScopeEnum = "Both"
	LayoutScopeEnumModel   LayoutScopeEnum = "Model"
	LayoutScopeEnumLayouts LayoutScopeEnum = "Layouts"
)

var layoutScopeEnumValues = []string{
	"Both",
	"Model",
	"Layouts",
}

// UnmarshalJSON accepts the enum value as a name or as a number (index of the value).
func (e *LayoutScopeEnum) UnmarshalJSON(data []byte) error {
	v, err := unmarshalEnum(data, layoutScopeEnumValues)
	if err != nil {
		return err
	}
	*e = LayoutScopeEnum(v)
	return nil
}
