/*
 * GroupDocs.Conversion Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

// Psd convert options
type PsdConvertOptions struct {
	// Bits count per color channel
	ChannelBitsCount *int32 `json:"ChannelBitsCount,omitempty"`
	// Color channels count
	ChannelsCount *int32 `json:"ChannelsCount,omitempty"`
	// Psd color mode
	ColorMode ColorModeEnum `json:"ColorMode,omitempty"`
	// Psd compression method
	CompressionMethod CompressionMethodEnum `json:"CompressionMethod,omitempty"`
	// Psd file version
	Version *int32 `json:"Version,omitempty"`
}
