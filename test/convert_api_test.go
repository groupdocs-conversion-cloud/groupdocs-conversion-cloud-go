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
	. "github.com/groupdocs-conversion-cloud/groupdocs-conversion-cloud-go/models"
)

func TestConvertDocument(t *testing.T) {
	client, ctx := setup(t)
	outFolder := tempFolder(t, client, ctx)

	settings := ConvertSettings{
		FilePath:   OnePageDocx.RemotePath(),
		Format:     "jpg",
		OutputPath: outFolder,
	}
	result, _, err := client.ConvertApi.ConvertDocument(ctx, settings)
	if err != nil {
		t.Fatal(err)
	}
	if len(result) == 0 || result[0].Size <= 0 {
		t.Fatalf("unexpected result %+v", result)
	}
}

func TestConvertDocumentDownload(t *testing.T) {
	client, ctx := setup(t)

	settings := ConvertSettings{
		FilePath: OnePageDocx.RemotePath(),
		Format:   "pdf",
	}
	file, _, err := client.ConvertApi.ConvertDocumentDownload(ctx, settings)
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

func TestConvertDocumentWithConvertOptions(t *testing.T) {
	client, ctx := setup(t)
	outFolder := tempFolder(t, client, ctx)

	settings := ConvertSettings{
		FilePath:   FourPagesDocx.RemotePath(),
		Format:     "pdf",
		OutputPath: outFolder,
		ConvertOptions: &PdfConvertOptions{
			FromPage:   PtrInt32(2),
			PagesCount: PtrInt32(2),
			Linearize:  PtrBool(false),
			PdfFormat:  PdfFormatEnumV17,
		},
	}
	result, _, err := client.ConvertApi.ConvertDocument(ctx, settings)
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 1 {
		t.Fatalf("unexpected result %+v", result)
	}

	metadata, _, err := client.InfoApi.GetDocumentMetadata(ctx, &conversion.InfoApiGetDocumentMetadataOpts{
		FilePath: optional.NewString(result[0].Path),
	})
	if err != nil {
		t.Fatal(err)
	}
	if metadata.PageCount != 2 {
		t.Errorf("expected 2 converted pages, got %d", metadata.PageCount)
	}
}

func TestConvertDocumentWithLoadOptions(t *testing.T) {
	client, ctx := setup(t)

	settings := ConvertSettings{
		FilePath:    PasswordProtectedDocx.RemotePath(),
		Format:      "pdf",
		LoadOptions: &WordProcessingLoadOptions{Password: PasswordProtectedDocx.Password},
	}
	file, _, err := client.ConvertApi.ConvertDocumentDownload(ctx, settings)
	if err != nil {
		t.Fatal(err)
	}
	if fileSize(t, file) <= 0 {
		t.Error("result is empty")
	}
}

func TestConvertDocumentToMarkdown(t *testing.T) {
	client, ctx := setup(t)

	settings := ConvertSettings{
		FilePath: OnePageDocx.RemotePath(),
		Format:   "md",
		ConvertOptions: &WordProcessingConvertOptions{
			MarkdownOptions: &MarkdownConvertOptions{ExportImagesAsBase64: PtrBool(true)},
		},
	}
	file, _, err := client.ConvertApi.ConvertDocumentDownload(ctx, settings)
	if err != nil {
		t.Fatal(err)
	}
	if fileSize(t, file) <= 0 {
		t.Error("result is empty")
	}
}

func TestConvertDocumentToDocLang(t *testing.T) {
	client, ctx := setup(t)

	settings := ConvertSettings{
		FilePath: OnePageDocx.RemotePath(),
		Format:   "dclg",
		ConvertOptions: &DocLangConvertOptions{
			IncludeLocations: PtrBool(false),
		},
	}
	file, _, err := client.ConvertApi.ConvertDocumentDownload(ctx, settings)
	if err != nil {
		t.Fatal(err)
	}
	if fileSize(t, file) <= 0 {
		t.Error("result is empty")
	}
}

func TestConvertDocumentDirect(t *testing.T) {
	client, ctx := setup(t)

	file, _, err := client.ConvertApi.ConvertDocumentDirect(ctx, "pdf", FourPagesDocx.Open(t), nil)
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

func TestConvertDocumentDirectWithOptions(t *testing.T) {
	client, ctx := setup(t)

	loadOptions := WordProcessingLoadOptions{
		Format:   "docx",
		Password: PasswordProtectedDocx.Password,
	}
	convertOptions := PdfConvertOptions{
		PagesCount: PtrInt32(1),
	}
	file, _, err := client.ConvertApi.ConvertDocumentDirect(ctx, "pdf", PasswordProtectedDocx.Open(t), &conversion.ConvertApiConvertDocumentDirectOpts{
		LoadOptions:    optional.NewInterface(loadOptions),
		ConvertOptions: optional.NewInterface(convertOptions),
	})
	if err != nil {
		t.Fatal(err)
	}
	if fileSize(t, file) <= 0 {
		t.Error("result is empty")
	}
}

func TestConvertDocumentReturnsFileNotFound(t *testing.T) {
	client, ctx := setup(t)

	settings := ConvertSettings{
		FilePath: NotExistDocx.RemotePath(),
		Format:   "pdf",
	}
	_, _, err := client.ConvertApi.ConvertDocumentDownload(ctx, settings)
	if err == nil {
		t.Fatal("expected an error")
	}
	if e := apiError(t, err); !strings.Contains(e.Message, NotExistDocx.FileName) {
		t.Errorf("unexpected error message %q", e.Message)
	}
	if !strings.Contains(err.Error(), NotExistDocx.FileName) {
		t.Errorf("error does not describe the problem: %q", err.Error())
	}
}
