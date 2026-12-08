/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

import (
	"encoding/json"
	"time"
)

// Operation status result
type OperationResult struct {
	Id       string                  `json:"Id"`
	Method   MethodEnum              `json:"Method,omitempty"`
	Status   StatusEnum              `json:"Status,omitempty"`
	Created  time.Time               `json:"Created,omitempty"`
	Started  time.Time               `json:"Started,omitempty"`
	Failed   time.Time               `json:"Failed,omitempty"`
	Canceled time.Time               `json:"Canceled,omitempty"`
	Finished time.Time               `json:"Finished,omitempty"`
	Result   []StoredConvertedResult `json:"Result,omitempty"`
	Error_   string                  `json:"Error,omitempty"`
}

// UnmarshalJSON decodes OperationResult, accepting dates with or without a time zone.
func (m *OperationResult) UnmarshalJSON(data []byte) error {
	type alias OperationResult
	aux := struct {
		*alias
		Created  *jsonTime `json:"Created"`
		Started  *jsonTime `json:"Started"`
		Failed   *jsonTime `json:"Failed"`
		Canceled *jsonTime `json:"Canceled"`
		Finished *jsonTime `json:"Finished"`
	}{alias: (*alias)(m)}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	if aux.Created != nil {
		m.Created = time.Time(*aux.Created)
	}
	if aux.Started != nil {
		m.Started = time.Time(*aux.Started)
	}
	if aux.Failed != nil {
		m.Failed = time.Time(*aux.Failed)
	}
	if aux.Canceled != nil {
		m.Canceled = time.Time(*aux.Canceled)
	}
	if aux.Finished != nil {
		m.Finished = time.Time(*aux.Finished)
	}
	return nil
}
