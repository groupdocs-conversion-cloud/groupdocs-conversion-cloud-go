/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

type StatusEnum string

const (
	StatusEnumCreated  StatusEnum = "Created"
	StatusEnumStarted  StatusEnum = "Started"
	StatusEnumFailed   StatusEnum = "Failed"
	StatusEnumCanceled StatusEnum = "Canceled"
	StatusEnumFinished StatusEnum = "Finished"
)

var statusEnumValues = []string{
	"Created",
	"Started",
	"Failed",
	"Canceled",
	"Finished",
}

// UnmarshalJSON accepts the enum value as a name or as a number (index of the value).
func (e *StatusEnum) UnmarshalJSON(data []byte) error {
	v, err := unmarshalEnum(data, statusEnumValues)
	if err != nil {
		return err
	}
	*e = StatusEnum(v)
	return nil
}
