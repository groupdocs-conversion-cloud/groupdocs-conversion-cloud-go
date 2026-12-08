/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

type PageModeEnum string

const (
	PageModeEnumUseNone        PageModeEnum = "UseNone"
	PageModeEnumUseOutlines    PageModeEnum = "UseOutlines"
	PageModeEnumUseThumbs      PageModeEnum = "UseThumbs"
	PageModeEnumFullScreen     PageModeEnum = "FullScreen"
	PageModeEnumUseOC          PageModeEnum = "UseOC"
	PageModeEnumUseAttachments PageModeEnum = "UseAttachments"
)

var pageModeEnumValues = []string{
	"UseNone",
	"UseOutlines",
	"UseThumbs",
	"FullScreen",
	"UseOC",
	"UseAttachments",
}

// UnmarshalJSON accepts the enum value as a name or as a number (index of the value).
func (e *PageModeEnum) UnmarshalJSON(data []byte) error {
	v, err := unmarshalEnum(data, pageModeEnumValues)
	if err != nil {
		return err
	}
	*e = PageModeEnum(v)
	return nil
}
