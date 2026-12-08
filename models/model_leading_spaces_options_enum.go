/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

type LeadingSpacesOptionsEnum string

const (
	LeadingSpacesOptionsEnumConvertToIndent LeadingSpacesOptionsEnum = "ConvertToIndent"
	LeadingSpacesOptionsEnumPreserve        LeadingSpacesOptionsEnum = "Preserve"
	LeadingSpacesOptionsEnumTrim            LeadingSpacesOptionsEnum = "Trim"
)

var leadingSpacesOptionsEnumValues = []string{
	"ConvertToIndent",
	"Preserve",
	"Trim",
}

// UnmarshalJSON accepts the enum value as a name or as a number (index of the value).
func (e *LeadingSpacesOptionsEnum) UnmarshalJSON(data []byte) error {
	v, err := unmarshalEnum(data, leadingSpacesOptionsEnumValues)
	if err != nil {
		return err
	}
	*e = LeadingSpacesOptionsEnum(v)
	return nil
}
