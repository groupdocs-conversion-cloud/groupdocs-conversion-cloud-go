/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

type CommentDisplayModeEnum string

const (
	CommentDisplayModeEnumHidden     CommentDisplayModeEnum = "Hidden"
	CommentDisplayModeEnumBalloon    CommentDisplayModeEnum = "Balloon"
	CommentDisplayModeEnumAnnotation CommentDisplayModeEnum = "Annotation"
)

var commentDisplayModeEnumValues = []string{
	"Hidden",
	"Balloon",
	"Annotation",
}

// UnmarshalJSON accepts the enum value as a name or as a number (index of the value).
func (e *CommentDisplayModeEnum) UnmarshalJSON(data []byte) error {
	v, err := unmarshalEnum(data, commentDisplayModeEnumValues)
	if err != nil {
		return err
	}
	*e = CommentDisplayModeEnum(v)
	return nil
}
