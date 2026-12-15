[**VkImageCompressionPropertiesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionPropertiesEXT.html) — Compression properties of an image

To query the compression properties of an image, add a [VkImageCompressionPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionPropertiesEXT.html) structure to the `pNext` chain of the [VkSubresourceLayout2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubresourceLayout2.html) structure in a call to [vkGetImageSubresourceLayout2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageSubresourceLayout2.html).

To determine the compression rates that are supported for a given image format, add a [VkImageCompressionPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionPropertiesEXT.html) structure to the `pNext` chain of the [VkImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageFormatProperties2.html) structure in a call to [vkGetPhysicalDeviceImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceImageFormatProperties2.html).

> Since fixed-rate compression is disabled by default, the [VkImageCompressionPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionPropertiesEXT.html) structure passed to [vkGetPhysicalDeviceImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceImageFormatProperties2.html) will not indicate any fixed-rate compression support unless a [VkImageCompressionControlEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionControlEXT.html) structure is also included in the `pNext` chain of the [VkPhysicalDeviceImageFormatInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageFormatInfo2.html) structure passed to the same command.

The `VkImageCompressionPropertiesEXT` structure is defined as:

```c
// Provided by VK_EXT_image_compression_control
typedef struct VkImageCompressionPropertiesEXT {
    VkStructureType sType;
    void* pNext;
    VkImageCompressionFlagsEXT imageCompressionFlags;
    VkImageCompressionFixedRateFlagsEXT imageCompressionFixedRateFlags;
} VkImageCompressionPropertiesEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `imageCompressionFlags` returns a value describing the compression controls that apply to the image. The value will be either [VK\_IMAGE\_COMPRESSION\_DEFAULT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionFlagBitsEXT.html) to indicate no fixed-rate compression, [VK\_IMAGE\_COMPRESSION\_FIXED\_RATE\_EXPLICIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionFlagBitsEXT.html) to indicate fixed-rate compression, or [VK\_IMAGE\_COMPRESSION\_DISABLED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionFlagBitsEXT.html) to indicate no compression.
- `imageCompressionFixedRateFlags` returns a [VkImageCompressionFixedRateFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionFixedRateFlagsEXT.html) value describing the compression rates that apply to the specified aspect of the image.

## See Also

[VK\_EXT\_image\_compression\_control](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_image_compression_control.html), [VkImageCompressionFixedRateFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionFixedRateFlagsEXT.html), [VkImageCompressionFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionFlagsEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
