/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package test

import (
	"os"
	"testing"
)

func TestDownloadFile(t *testing.T) {
	client, ctx := setup(t)

	file, _, err := client.FileApi.DownloadFile(ctx, OnePageDocx.RemotePath(), nil)
	if err != nil {
		t.Fatal(err)
	}
	local, err := os.Stat(OnePageDocx.LocalPath())
	if err != nil {
		t.Fatal(err)
	}
	if size := fileSize(t, file); size != local.Size() {
		t.Errorf("downloaded %d bytes, expected %d", size, local.Size())
	}
}

func TestUploadCopyMoveDeleteFile(t *testing.T) {
	client, ctx := setup(t)
	folder := tempFolder(t, client, ctx)

	// path with characters that must be escaped in the URL
	path := folder + "/sub folder/one page #1.docx"
	uploaded, _, err := client.FileApi.UploadFile(ctx, path, OnePageDocx.Open(t), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(uploaded.Uploaded) != 1 || len(uploaded.Errors) != 0 {
		t.Fatalf("unexpected upload result %+v", uploaded)
	}
	assertExists(t, client, ctx, path, true)

	copyPath := folder + "/copy.docx"
	if _, err = client.FileApi.CopyFile(ctx, path, copyPath, nil); err != nil {
		t.Fatal(err)
	}
	assertExists(t, client, ctx, copyPath, true)

	movePath := folder + "/moved.docx"
	if _, err = client.FileApi.MoveFile(ctx, copyPath, movePath, nil); err != nil {
		t.Fatal(err)
	}
	assertExists(t, client, ctx, copyPath, false)
	assertExists(t, client, ctx, movePath, true)

	if _, err = client.FileApi.DeleteFile(ctx, movePath, nil); err != nil {
		t.Fatal(err)
	}
	assertExists(t, client, ctx, movePath, false)
}
