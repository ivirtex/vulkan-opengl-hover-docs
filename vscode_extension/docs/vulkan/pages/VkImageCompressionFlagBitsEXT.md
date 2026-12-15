[**VkImageCompressionFlagBitsEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionFlagBitsEXT.html) — Bitmask specifying image compression controls

Possible values of [VkImageCompressionControlEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionControlEXT.html)::`flags`, specifying compression controls for an image, are:

```c
// Provided by VK_EXT_image_compression_control
typedef enum VkImageCompressionFlagBitsEXT {
    VK_IMAGE_COMPRESSION_DEFAULT_EXT = 0,
    VK_IMAGE_COMPRESSION_FIXED_RATE_DEFAULT_EXT = 0x00000001,
    VK_IMAGE_COMPRESSION_FIXED_RATE_EXPLICIT_EXT = 0x00000002,
    VK_IMAGE_COMPRESSION_DISABLED_EXT = 0x00000004,
} VkImageCompressionFlagBitsEXT;
```

## Description

- [VK\_IMAGE\_COMPRESSION\_DEFAULT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionFlagBitsEXT.html) specifies that the default image compression setting is used. Implementations **must** not apply fixed-rate compression.
- [VK\_IMAGE\_COMPRESSION\_FIXED\_RATE\_DEFAULT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionFlagBitsEXT.html) specifies that the implementation **may** choose any supported fixed-rate compression setting in an implementation-defined manner based on the properties of the image.
- [VK\_IMAGE\_COMPRESSION\_FIXED\_RATE\_EXPLICIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionFlagBitsEXT.html) specifies that fixed-rate compression **may** be used and that the allowed compression rates are specified by [VkImageCompressionControlEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionControlEXT.html)::`pFixedRateFlags`.
- [VK\_IMAGE\_COMPRESSION\_DISABLED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionFlagBitsEXT.html) specifies that all lossless and fixed-rate compression **should** be disabled.

If [VkImageCompressionControlEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionControlEXT.html)::`flags` is [VK\_IMAGE\_COMPRESSION\_FIXED\_RATE\_EXPLICIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionFlagBitsEXT.html), then the `i`th member of the `pFixedRateFlags` array specifies the allowed compression rates for the image’s `i`th plane.

> If [VK\_IMAGE\_COMPRESSION\_DISABLED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionFlagBitsEXT.html) is included in [VkImageCompressionControlEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionControlEXT.html)::`flags`, both lossless and fixed-rate compression will be disabled. This is likely to have a negative impact on performance and is only intended to be used for debugging purposes.

## See Also

[VK\_EXT\_image\_compression\_control](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_image_compression_control.html), [VkImageCompressionFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionFlagsEXT.html)
