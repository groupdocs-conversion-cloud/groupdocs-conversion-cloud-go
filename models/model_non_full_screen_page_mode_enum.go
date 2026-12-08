/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

type NonFullScreenPageModeEnum string

const (
	NonFullScreenPageModeEnumUseNone        NonFullScreenPageModeEnum = "UseNone"
	NonFullScreenPageModeEnumUseOutlines    NonFullScreenPageModeEnum = "UseOutlines"
	NonFullScreenPageModeEnumUseThumbs      NonFullScreenPageModeEnum = "UseThumbs"
	NonFullScreenPageModeEnumFullScreen     NonFullScreenPageModeEnum = "FullScreen"
	NonFullScreenPageModeEnumUseOC          NonFullScreenPageModeEnum = "UseOC"
	NonFullScreenPageModeEnumUseAttachments NonFullScreenPageModeEnum = "UseAttachments"
)

var nonFullScreenPageModeEnumValues = []string{
	"UseNone",
	"UseOutlines",
	"UseThumbs",
	"FullScreen",
	"UseOC",
	"UseAttachments",
}

// UnmarshalJSON accepts the enum value as a name or as a number (index of the value).
func (e *NonFullScreenPageModeEnum) UnmarshalJSON(data []byte) error {
	v, err := unmarshalEnum(data, nonFullScreenPageModeEnumValues)
	if err != nil {
		return err
	}
	*e = NonFullScreenPageModeEnum(v)
	return nil
}
