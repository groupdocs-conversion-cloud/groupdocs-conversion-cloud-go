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

func TestGetDiscUsage(t *testing.T) {
	client, ctx := setup(t)

	usage, _, err := client.StorageApi.GetDiscUsage(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if usage.TotalSize <= 0 || usage.UsedSize <= 0 {
		t.Errorf("unexpected disc usage %+v", usage)
	}
}

func TestStorageExists(t *testing.T) {
	client, ctx := setup(t)

	result, _, err := client.StorageApi.StorageExists(ctx, "First Storage")
	if err != nil {
		t.Fatal(err)
	}
	if !result.Exists {
		t.Error("storage does not exist")
	}
}

func TestGetFileVersions(t *testing.T) {
	client, ctx := setup(t)

	versions, _, err := client.StorageApi.GetFileVersions(ctx, OnePageDocx.RemotePath(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(versions.Value) == 0 || versions.Value[0].Name != OnePageDocx.FileName || versions.Value[0].ModifiedDate.IsZero() {
		t.Errorf("unexpected versions %+v", versions)
	}
}

func TestObjectExists(t *testing.T) {
	client, ctx := setup(t)

	result, _, err := client.StorageApi.ObjectExists(ctx, OnePageDocx.RemotePath(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Exists || result.IsFolder {
		t.Errorf("unexpected result %+v", result)
	}

	result, _, err = client.StorageApi.ObjectExists(ctx, NotExistDocx.RemotePath(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.Exists {
		t.Errorf("unexpected result %+v", result)
	}
}
