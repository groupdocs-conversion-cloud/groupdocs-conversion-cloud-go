/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

type PdfFormatEnum string

const (
	PdfFormatEnumDefault PdfFormatEnum = "Default"
	PdfFormatEnumPdfA1A  PdfFormatEnum = "PdfA_1A"
	PdfFormatEnumPdfA1B  PdfFormatEnum = "PdfA_1B"
	PdfFormatEnumPdfA2A  PdfFormatEnum = "PdfA_2A"
	PdfFormatEnumPdfA3A  PdfFormatEnum = "PdfA_3A"
	PdfFormatEnumPdfA2B  PdfFormatEnum = "PdfA_2B"
	PdfFormatEnumPdfA2U  PdfFormatEnum = "PdfA_2U"
	PdfFormatEnumPdfA3B  PdfFormatEnum = "PdfA_3B"
	PdfFormatEnumPdfA3U  PdfFormatEnum = "PdfA_3U"
	PdfFormatEnumV13     PdfFormatEnum = "v1_3"
	PdfFormatEnumV14     PdfFormatEnum = "v1_4"
	PdfFormatEnumV15     PdfFormatEnum = "v1_5"
	PdfFormatEnumV16     PdfFormatEnum = "v1_6"
	PdfFormatEnumV17     PdfFormatEnum = "v1_7"
	PdfFormatEnumPdfX1A  PdfFormatEnum = "PdfX_1A"
	PdfFormatEnumPdfX3   PdfFormatEnum = "PdfX3"
)

var pdfFormatEnumValues = []string{
	"Default",
	"PdfA_1A",
	"PdfA_1B",
	"PdfA_2A",
	"PdfA_3A",
	"PdfA_2B",
	"PdfA_2U",
	"PdfA_3B",
	"PdfA_3U",
	"v1_3",
	"v1_4",
	"v1_5",
	"v1_6",
	"v1_7",
	"PdfX_1A",
	"PdfX3",
}

// UnmarshalJSON accepts the enum value as a name or as a number (index of the value).
func (e *PdfFormatEnum) UnmarshalJSON(data []byte) error {
	v, err := unmarshalEnum(data, pdfFormatEnumValues)
	if err != nil {
		return err
	}
	*e = PdfFormatEnum(v)
	return nil
}
