/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

type NotesPositionEnum string

const (
	NotesPositionEnumNone            NotesPositionEnum = "None"
	NotesPositionEnumBottomTruncated NotesPositionEnum = "BottomTruncated"
	NotesPositionEnumBottomFull      NotesPositionEnum = "BottomFull"
)

var notesPositionEnumValues = []string{
	"None",
	"BottomTruncated",
	"BottomFull",
}

// UnmarshalJSON accepts the enum value as a name or as a number (index of the value).
func (e *NotesPositionEnum) UnmarshalJSON(data []byte) error {
	v, err := unmarshalEnum(data, notesPositionEnumValues)
	if err != nil {
		return err
	}
	*e = NotesPositionEnum(v)
	return nil
}
