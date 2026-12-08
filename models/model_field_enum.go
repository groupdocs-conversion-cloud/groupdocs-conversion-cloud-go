/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

type FieldEnum string

const (
	FieldEnumStart             FieldEnum = "Start"
	FieldEnumTabField          FieldEnum = "TabField"
	FieldEnumSubject           FieldEnum = "Subject"
	FieldEnumShowTimeAs        FieldEnum = "ShowTimeAs"
	FieldEnumSent              FieldEnum = "Sent"
	FieldEnumRequiredAttendees FieldEnum = "RequiredAttendees"
	FieldEnumRecurrencePattern FieldEnum = "RecurrencePattern"
	FieldEnumRecurrence        FieldEnum = "Recurrence"
	FieldEnumPageHeader        FieldEnum = "PageHeader"
	FieldEnumOrganizer         FieldEnum = "Organizer"
	FieldEnumLocation          FieldEnum = "Location"
	FieldEnumImportance        FieldEnum = "Importance"
	FieldEnumFrom              FieldEnum = "From"
	FieldEnumEnd               FieldEnum = "End"
	FieldEnumBcc               FieldEnum = "Bcc"
	FieldEnumAttachments       FieldEnum = "Attachments"
	FieldEnumTo                FieldEnum = "To"
)

var fieldEnumValues = []string{
	"Start",
	"TabField",
	"Subject",
	"ShowTimeAs",
	"Sent",
	"RequiredAttendees",
	"RecurrencePattern",
	"Recurrence",
	"PageHeader",
	"Organizer",
	"Location",
	"Importance",
	"From",
	"End",
	"Bcc",
	"Attachments",
	"To",
}

// UnmarshalJSON accepts the enum value as a name or as a number (index of the value).
func (e *FieldEnum) UnmarshalJSON(data []byte) error {
	v, err := unmarshalEnum(data, fieldEnumValues)
	if err != nil {
		return err
	}
	*e = FieldEnum(v)
	return nil
}
