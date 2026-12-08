/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

type PrintCommentsEnum string

const (
	PrintCommentsEnumPrintInPlace              PrintCommentsEnum = "PrintInPlace"
	PrintCommentsEnumPrintNoComments           PrintCommentsEnum = "PrintNoComments"
	PrintCommentsEnumPrintSheetEnd             PrintCommentsEnum = "PrintSheetEnd"
	PrintCommentsEnumPrintWithThreadedComments PrintCommentsEnum = "PrintWithThreadedComments"
)

var printCommentsEnumValues = []string{
	"PrintInPlace",
	"PrintNoComments",
	"PrintSheetEnd",
	"PrintWithThreadedComments",
}

// UnmarshalJSON accepts the enum value as a name or as a number (index of the value).
func (e *PrintCommentsEnum) UnmarshalJSON(data []byte) error {
	v, err := unmarshalEnum(data, printCommentsEnumValues)
	if err != nil {
		return err
	}
	*e = PrintCommentsEnum(v)
	return nil
}
