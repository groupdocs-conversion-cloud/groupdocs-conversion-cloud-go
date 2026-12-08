/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

type CommentsPositionEnum string

const (
	CommentsPositionEnumNone   CommentsPositionEnum = "None"
	CommentsPositionEnumBottom CommentsPositionEnum = "Bottom"
	CommentsPositionEnumRight  CommentsPositionEnum = "Right"
)

var commentsPositionEnumValues = []string{
	"None",
	"Bottom",
	"Right",
}

// UnmarshalJSON accepts the enum value as a name or as a number (index of the value).
func (e *CommentsPositionEnum) UnmarshalJSON(data []byte) error {
	v, err := unmarshalEnum(data, commentsPositionEnumValues)
	if err != nil {
		return err
	}
	*e = CommentsPositionEnum(v)
	return nil
}
