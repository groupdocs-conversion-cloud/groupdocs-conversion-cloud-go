/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

// Models unit tests (do not require a cloud connection)

func toMap(t *testing.T, v interface{}) map[string]interface{} {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]interface{}
	if err = json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func assertJson(t *testing.T, expected map[string]interface{}, v interface{}) {
	t.Helper()
	if actual := toMap(t, v); !reflect.DeepEqual(expected, actual) {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}

func TestUnsetOptionsAreNotSerialized(t *testing.T) {
	// options which are not set are omitted, so the service uses its defaults
	assertJson(t, map[string]interface{}{}, PdfConvertOptions{})
	assertJson(t, map[string]interface{}{}, EmailLoadOptions{})
	assertJson(t, map[string]interface{}{}, WordProcessingLoadOptions{})
	assertJson(t, map[string]interface{}{}, CadLoadOptions{})
}

func TestZeroValuesAreSerializedWhenSet(t *testing.T) {
	options := EmailLoadOptions{
		DisplayHeader:         PtrBool(false),
		DisplayEmailAddresses: PtrBool(false),
	}
	assertJson(t, map[string]interface{}{"DisplayHeader": false, "DisplayEmailAddresses": false}, options)

	assertJson(t, map[string]interface{}{"FromPage": 0.0, "Zoom": 100.0},
		PdfConvertOptions{FromPage: PtrInt32(0), Zoom: Ptr[int32](100)})
}

func TestConvertSettings(t *testing.T) {
	settings := ConvertSettings{
		FilePath: "WordProcessing/one-page.docx",
		Format:   "pdf",
		LoadOptions: &WordProcessingLoadOptions{
			Password: "password",
		},
		ConvertOptions: &PdfConvertOptions{
			Dpi:       PtrInt32(300),
			PdfFormat: PdfFormatEnumPdfA1A,
			WatermarkOptions: &WatermarkOptions{
				Text:  "Watermark",
				Color: "Red",
				Bold:  PtrBool(true),
			},
		},
	}
	assertJson(t, map[string]interface{}{
		"FilePath":    "WordProcessing/one-page.docx",
		"Format":      "pdf",
		"LoadOptions": map[string]interface{}{"Password": "password"},
		"ConvertOptions": map[string]interface{}{
			"Dpi":              300.0,
			"PdfFormat":        "PdfA_1A",
			"WatermarkOptions": map[string]interface{}{"Text": "Watermark", "Color": "Red", "Bold": true},
		},
	}, settings)
}

func TestDocLangLoadOptions(t *testing.T) {
	assertJson(t, map[string]interface{}{"Format": "dclx"}, DocLangLoadOptions{Format: "dclx"})
}

func TestDocLangConvertOptions(t *testing.T) {
	options := DocLangConvertOptions{
		IncludeLocations:  PtrBool(false),
		IncludePageImages: PtrBool(true),
		FromPage:          PtrInt32(1),
		PagesCount:        PtrInt32(2),
	}
	assertJson(t, map[string]interface{}{
		"IncludeLocations": false, "IncludePageImages": true, "FromPage": 1.0, "PagesCount": 2.0,
	}, options)
}

func TestSvgLoadOptions(t *testing.T) {
	options := SvgLoadOptions{
		Format:                "svg",
		MinimumWidth:          PtrInt32(1024),
		MinimumHeight:         PtrInt32(768),
		CropToContentBounds:   PtrBool(true),
		SkipExternalResources: PtrBool(false),
	}
	assertJson(t, map[string]interface{}{
		"Format": "svg", "MinimumWidth": 1024.0, "MinimumHeight": 768.0,
		"CropToContentBounds": true, "SkipExternalResources": false,
	}, options)

	settings := ConvertSettings{FilePath: "Svg/sample.svg", Format: "png", LoadOptions: &SvgLoadOptions{MinimumWidth: PtrInt32(1200)}}
	if loadOptions := toMap(t, settings)["LoadOptions"]; !reflect.DeepEqual(map[string]interface{}{"MinimumWidth": 1200.0}, loadOptions) {
		t.Errorf("unexpected load options %v", loadOptions)
	}
}

func TestCadLayoutScope(t *testing.T) {
	assertJson(t, map[string]interface{}{"LayoutScope": "Layouts", "DrawType": "UseObjectColor"},
		CadLoadOptions{LayoutScope: LayoutScopeEnumLayouts, DrawType: DrawTypeEnumUseObjectColor})

	// the service may return enum as a number
	var options CadLoadOptions
	if err := json.Unmarshal([]byte(`{"layoutScope": 2}`), &options); err != nil {
		t.Fatal(err)
	}
	if options.LayoutScope != LayoutScopeEnumLayouts {
		t.Errorf("unexpected layout scope %q", options.LayoutScope)
	}
	if err := json.Unmarshal([]byte(`{"layoutScope": 3}`), &options); err == nil {
		t.Error("expected an error for out of range enum value")
	}
}

func TestEmailMergeAttachmentsAndPageLayout(t *testing.T) {
	options := EmailLoadOptions{
		MergeAttachments: PtrBool(true),
		PageLayout:       ScaleLayoutEnumScaleToPageWidth,
	}
	assertJson(t, map[string]interface{}{"MergeAttachments": true, "PageLayout": "ScaleToPageWidth"}, options)

	var decoded EmailLoadOptions
	if err := json.Unmarshal([]byte(`{"pageLayout": 2}`), &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.PageLayout != ScaleLayoutEnumScaleToPageHeight {
		t.Errorf("unexpected page layout %q", decoded.PageLayout)
	}
}

func TestWebLoadOptionsPageLayout(t *testing.T) {
	assertJson(t, map[string]interface{}{"PageLayout": "ScaleToPageHeight", "RenderingMode": "AbsolutePositioning"},
		WebLoadOptions{PageLayout: ScaleLayoutEnumScaleToPageHeight, RenderingMode: HtmlRenderingModeEnumAbsolutePositioning})
}

func TestSkipExternalResources(t *testing.T) {
	for _, options := range []interface{}{
		FinanceLoadOptions{SkipExternalResources: PtrBool(false)},
		ThreeDLoadOptions{SkipExternalResources: PtrBool(false)},
		SvgLoadOptions{SkipExternalResources: PtrBool(false)},
		WebLoadOptions{SkipExternalResources: PtrBool(false)},
		WordProcessingLoadOptions{SkipExternalResources: PtrBool(false)},
	} {
		assertJson(t, map[string]interface{}{"SkipExternalResources": false}, options)
	}
}

func TestMarkdownConvertOptions(t *testing.T) {
	settings := ConvertSettings{
		FilePath: "WordProcessing/one-page.docx",
		Format:   "md",
		ConvertOptions: &WordProcessingConvertOptions{
			MarkdownOptions: &MarkdownConvertOptions{ExportImagesAsBase64: PtrBool(false)},
		},
	}
	convertOptions := toMap(t, settings)["ConvertOptions"].(map[string]interface{})
	if !reflect.DeepEqual(map[string]interface{}{"ExportImagesAsBase64": false}, convertOptions["MarkdownOptions"]) {
		t.Errorf("unexpected convert options %v", convertOptions)
	}
}

func TestMarkdownConvertOptionsDeserialization(t *testing.T) {
	// the service responds with camelCase property names
	var options WordProcessingConvertOptions
	err := json.Unmarshal([]byte(`{"markdownOptions": {"exportImagesAsBase64": false}, "pdfRecognitionMode": "Flow"}`), &options)
	if err != nil {
		t.Fatal(err)
	}
	if options.MarkdownOptions == nil || options.MarkdownOptions.ExportImagesAsBase64 == nil || *options.MarkdownOptions.ExportImagesAsBase64 {
		t.Errorf("unexpected markdown options %+v", options.MarkdownOptions)
	}
	if options.PdfRecognitionMode != PdfRecognitionModeEnumFlow {
		t.Errorf("unexpected pdf recognition mode %q", options.PdfRecognitionMode)
	}
}

func TestWebSlideShow(t *testing.T) {
	assertJson(t, map[string]interface{}{"SlideShow": true}, WebConvertOptions{SlideShow: PtrBool(true)})

	var options WebConvertOptions
	if err := json.Unmarshal([]byte(`{"slideShow": true}`), &options); err != nil {
		t.Fatal(err)
	}
	if options.SlideShow == nil || !*options.SlideShow {
		t.Error("SlideShow is not deserialized")
	}
}

func TestImageConvertOptionsFormatSpecificOptions(t *testing.T) {
	options := ImageConvertOptions{
		Width:       PtrInt32(800),
		JpegOptions: &JpgConvertOptions{Quality: PtrInt32(90)},
		TiffOptions: &TiffConvertOptions{Compression: CompressionEnumLzw},
	}
	assertJson(t, map[string]interface{}{
		"Width":       800.0,
		"JpegOptions": map[string]interface{}{"Quality": 90.0},
		"TiffOptions": map[string]interface{}{"Compression": "Lzw"},
	}, options)
}

func TestOperationResultDeserialization(t *testing.T) {
	data := `{"id":"b9f55dee","method":"ConvertAndSave","status":4,"created":"2026-12-07T08:28:46.540012Z",
		"failed":null,"result":[{"name":"one-page.pdf","size":18194,"path":"converted/one-page.pdf"}],"error":null}`
	var result OperationResult
	if err := json.Unmarshal([]byte(data), &result); err != nil {
		t.Fatal(err)
	}
	if result.Id != "b9f55dee" || result.Method != MethodEnumConvertAndSave || result.Status != StatusEnumFinished {
		t.Errorf("unexpected result %+v", result)
	}
	if result.Created.IsZero() || !result.Failed.IsZero() || len(result.Result) != 1 || result.Result[0].Size != 18194 {
		t.Errorf("unexpected result %+v", result)
	}
}

func TestDatesWithAndWithoutTimeZone(t *testing.T) {
	// dates of documents are returned without a time zone
	data := `{"fileType":"pdf","pageCount":2,"createdDate":"2016-05-18T00:00:00","modifiedDate":"2026-12-07T07:41:29.381Z","layers":null}`
	var metadata DocumentMetadata
	if err := json.Unmarshal([]byte(data), &metadata); err != nil {
		t.Fatal(err)
	}
	if metadata.FileType != "pdf" || metadata.PageCount != 2 {
		t.Errorf("unexpected metadata %+v", metadata)
	}
	if got := metadata.CreatedDate.Format(time.RFC3339); got != "2016-05-18T00:00:00Z" {
		t.Errorf("unexpected created date %s", got)
	}
	if got := metadata.ModifiedDate.Format(time.RFC3339Nano); got != "2026-12-07T07:41:29.381Z" {
		t.Errorf("unexpected modified date %s", got)
	}

	var file StorageFile
	if err := json.Unmarshal([]byte(`{"name":"a.docx","modifiedDate":null,"size":1}`), &file); err != nil {
		t.Fatal(err)
	}
	if file.Name != "a.docx" || file.Size != 1 || !file.ModifiedDate.IsZero() {
		t.Errorf("unexpected file %+v", file)
	}

	if err := json.Unmarshal([]byte(`{"modifiedDate":"yesterday"}`), &file); err == nil {
		t.Error("expected an error for an invalid date")
	}
}

func TestErrorResponseDeserialization(t *testing.T) {
	data := `{"requestId":"1","error":{"code":"errorAuthorization","message":"ClientId is undefined.",
		"dateTime":"2026-12-07T08:29:24.4396294Z","innerError":{"code":"inner","dateTime":"2026-12-07T08:29:24"}}}`
	var response ApiErrorResponse
	if err := json.Unmarshal([]byte(data), &response); err != nil {
		t.Fatal(err)
	}
	if response.RequestId != "1" || response.Error_ == nil || response.Error_.Message != "ClientId is undefined." ||
		response.Error_.DateTime.IsZero() || response.Error_.InnerError == nil || response.Error_.InnerError.DateTime.IsZero() {
		t.Errorf("unexpected response %+v", response)
	}
}

func TestDeprecatedEnumValue(t *testing.T) {
	if HtmlRenderingModeEnumAbsolute != HtmlRenderingModeEnumAbsolutePositioning {
		t.Error("deprecated constant has a different value")
	}
}
