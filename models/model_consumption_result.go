/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

// Metered license consumption information
type ConsumptionResult struct {
	// Amount of used credits
	Credit float64 `json:"Credit"`
	// Amount of MBs processed
	Quantity float64 `json:"Quantity"`
	// Billed API calls number
	BilledApiCalls float64 `json:"BilledApiCalls"`
}
