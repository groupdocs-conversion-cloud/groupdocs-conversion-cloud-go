/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package test

import (
	"testing"
)

func TestGetConsumptionCredit(t *testing.T) {
	client, ctx := setup(t)

	result, _, err := client.LicenseApi.GetConsumptionCredit(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if result.Credit < 0 || result.Quantity < 0 || result.BilledApiCalls < 0 {
		t.Errorf("unexpected consumption %+v", result)
	}
}
