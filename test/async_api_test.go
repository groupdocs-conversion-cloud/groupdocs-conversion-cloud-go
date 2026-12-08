/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package test

import (
	"context"
	"testing"
	"time"

	conversion "github.com/groupdocs-conversion-cloud/groupdocs-conversion-cloud-go"
	. "github.com/groupdocs-conversion-cloud/groupdocs-conversion-cloud-go/models"
)

// waitForOperation polls the status of an async operation until it is completed.
func waitForOperation(t *testing.T, client *conversion.APIClient, ctx context.Context, id string) OperationResult {
	t.Helper()
	deadline := time.Now().Add(2 * time.Minute)
	for {
		status, _, err := client.AsyncApi.GetOperationStatus(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		switch status.Status {
		case StatusEnumFinished:
			return status
		case StatusEnumFailed, StatusEnumCanceled:
			t.Fatalf("operation %s: %s %s", id, status.Status, status.Error_)
		}
		if time.Now().After(deadline) {
			t.Fatalf("operation %s is not completed in time, status %s", id, status.Status)
		}
		time.Sleep(2 * time.Second)
	}
}

func TestStartConvertAndSave(t *testing.T) {
	client, ctx := setup(t)
	outFolder := tempFolder(t, client, ctx)

	settings := ConvertSettings{
		FilePath:   OnePageDocx.RemotePath(),
		Format:     "pdf",
		OutputPath: outFolder,
	}
	id, _, err := client.AsyncApi.StartConvertAndSave(ctx, settings)
	if err != nil {
		t.Fatal(err)
	}
	if id == "" {
		t.Fatal("operation id is empty")
	}

	status := waitForOperation(t, client, ctx, id)
	if status.Id != id || status.Method != MethodEnumConvertAndSave {
		t.Errorf("unexpected operation %+v", status)
	}
	if len(status.Result) == 0 || status.Result[0].Size <= 0 {
		t.Errorf("unexpected result %+v", status.Result)
	}
}

func TestStartConvert(t *testing.T) {
	client, ctx := setup(t)

	id, _, err := client.AsyncApi.StartConvert(ctx, "pdf", OnePageDocx.Open(t), nil)
	if err != nil {
		t.Fatal(err)
	}

	status := waitForOperation(t, client, ctx, id)
	if status.Method != MethodEnumConvert {
		t.Errorf("unexpected operation %+v", status)
	}

	file, _, err := client.AsyncApi.GetOperationResult(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if header := fileHeader(t, file, 4); header != "%PDF" {
		t.Errorf("result is not a PDF document: %q", header)
	}
	if fileSize(t, file) <= 0 {
		t.Error("result is empty")
	}
}

func TestGetOperationStatusReturnsNotFound(t *testing.T) {
	client, ctx := setup(t)

	_, resp, err := client.AsyncApi.GetOperationStatus(ctx, "00000000-0000-0000-0000-000000000000")
	if err == nil {
		t.Fatal("expected an error")
	}
	if resp == nil || resp.StatusCode != 404 {
		t.Errorf("expected 404 response, got %v", resp)
	}
}
