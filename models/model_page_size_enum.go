/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

type PageSizeEnum string

const (
	PageSizeEnumDefault    PageSizeEnum = "Default"
	PageSizeEnumA3         PageSizeEnum = "A3"
	PageSizeEnumStatement  PageSizeEnum = "Statement"
	PageSizeEnumQuarto     PageSizeEnum = "Quarto"
	PageSizeEnumPaper11x17 PageSizeEnum = "Paper11x17"
	PageSizeEnumPaper10x14 PageSizeEnum = "Paper10x14"
	PageSizeEnumLetter     PageSizeEnum = "Letter"
	PageSizeEnumLegal      PageSizeEnum = "Legal"
	PageSizeEnumLedger     PageSizeEnum = "Ledger"
	PageSizeEnumFolio      PageSizeEnum = "Folio"
	PageSizeEnumExecutive  PageSizeEnum = "Executive"
	PageSizeEnumEnvelopeDL PageSizeEnum = "EnvelopeDL"
	PageSizeEnumCustom     PageSizeEnum = "Custom"
	PageSizeEnumB5         PageSizeEnum = "B5"
	PageSizeEnumB4         PageSizeEnum = "B4"
	PageSizeEnumA5         PageSizeEnum = "A5"
	PageSizeEnumA4         PageSizeEnum = "A4"
	PageSizeEnumTabloid    PageSizeEnum = "Tabloid"
)

var pageSizeEnumValues = []string{
	"Default",
	"A3",
	"Statement",
	"Quarto",
	"Paper11x17",
	"Paper10x14",
	"Letter",
	"Legal",
	"Ledger",
	"Folio",
	"Executive",
	"EnvelopeDL",
	"Custom",
	"B5",
	"B4",
	"A5",
	"A4",
	"Tabloid",
}

// UnmarshalJSON accepts the enum value as a name or as a number (index of the value).
func (e *PageSizeEnum) UnmarshalJSON(data []byte) error {
	v, err := unmarshalEnum(data, pageSizeEnumValues)
	if err != nil {
		return err
	}
	*e = PageSizeEnum(v)
	return nil
}
