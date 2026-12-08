/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package test

import (
	"strings"
	"testing"

	"github.com/antihax/optional"
	conversion "github.com/groupdocs-conversion-cloud/groupdocs-conversion-cloud-go"
)

func TestGetSupportedConversionTypes(t *testing.T) {
	client, ctx := setup(t)

	formats, _, err := client.InfoApi.GetSupportedConversionTypes(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(formats) == 0 {
		t.Fatal("no supported formats")
	}
	for _, f := range formats {
		if f.SourceFormat == "" || len(f.TargetFormats) == 0 {
			t.Errorf("unexpected format %+v", f)
		}
	}
}

func TestGetSupportedConversionTypesForFormat(t *testing.T) {
	client, ctx := setup(t)

	formats, _, err := client.InfoApi.GetSupportedConversionTypes(ctx, &conversion.InfoApiGetSupportedConversionTypesOpts{
		Format: optional.NewString("docx"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(formats) != 1 || formats[0].SourceFormat != "docx" {
		t.Fatalf("unexpected formats %+v", formats)
	}
	targets := strings.Join(formats[0].TargetFormats, ",")
	for _, target := range []string{"pdf", "md", "dclg", "dclx"} {
		if !strings.Contains(","+targets+",", ","+target+",") {
			t.Errorf("docx cannot be converted to %s: %s", target, targets)
		}
	}
}

func TestGetDocumentMetadata(t *testing.T) {
	client, ctx := setup(t)

	metadata, _, err := client.InfoApi.GetDocumentMetadata(ctx, &conversion.InfoApiGetDocumentMetadataOpts{
		FilePath: optional.NewString(FourPagesDocx.RemotePath()),
	})
	if err != nil {
		t.Fatal(err)
	}
	if metadata.PageCount != 4 || metadata.FileType != "docx" {
		t.Errorf("unexpected metadata %+v", metadata)
	}
}

func TestGetDocumentMetadataReturnsFileNotFound(t *testing.T) {
	client, ctx := setup(t)

	_, _, err := client.InfoApi.GetDocumentMetadata(ctx, &conversion.InfoApiGetDocumentMetadataOpts{
		FilePath: optional.NewString(NotExistDocx.RemotePath()),
	})
	if err == nil {
		t.Fatal("expected an error")
	}
	e := apiError(t, err)
	if !strings.Contains(e.Message, "AmazonS3 Storage exception") || !strings.Contains(e.Message, NotExistDocx.FileName) {
		t.Errorf("unexpected error message %q", e.Message)
	}
}
