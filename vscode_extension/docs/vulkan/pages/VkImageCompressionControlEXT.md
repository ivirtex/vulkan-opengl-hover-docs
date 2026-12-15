[**VkImageCompressionControlEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionControlEXT.html) — Specify image compression properties

If the `pNext` list of [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html) includes a `VkImageCompressionControlEXT` structure, then that structure describes compression controls for this image.

The `VkImageCompressionControlEXT` structure is defined as:

```c
// Provided by VK_EXT_image_compression_control
typedef struct VkImageCompressionControlEXT {
    VkStructureType sType;
    const void* pNext;
    VkImageCompressionFlagsEXT flags;
    uint32_t compressionControlPlaneCount;
    VkImageCompressionFixedRateFlagsEXT* pFixedRateFlags;
} VkImageCompressionControlEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkImageCompressionFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionFlagBitsEXT.html) describing compression controls for the image.
- `compressionControlPlaneCount` is the number of entries in the `pFixedRateFlags` array.
- `pFixedRateFlags` is `NULL` or a pointer to an array of [VkImageCompressionFixedRateFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionFixedRateFlagsEXT.html) bitfields describing allowed fixed-rate compression rates of each image plane. It is ignored if `flags` does not include [VK\_IMAGE\_COMPRESSION\_FIXED\_RATE\_EXPLICIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionFlagBitsEXT.html).

## Description

If enabled, fixed-rate compression is done in an implementation-defined manner and **may** be applied at block granularity. In that case, a write to an individual texel **may** modify the value of other texels in the same block.

### Valid Usage

- `flags` **must** be one of [VK\_IMAGE\_COMPRESSION\_DEFAULT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionFlagBitsEXT.html), [VK\_IMAGE\_COMPRESSION\_FIXED\_RATE\_DEFAULT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionFlagBitsEXT.html), [VK\_IMAGE\_COMPRESSION\_FIXED\_RATE\_EXPLICIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionFlagBitsEXT.html), or [VK\_IMAGE\_COMPRESSION\_DISABLED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionFlagBitsEXT.html)
- If `flags` includes [VK\_IMAGE\_COMPRESSION\_FIXED\_RATE\_EXPLICIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionFlagBitsEXT.html), `pFixedRateFlags` **must** not be `NULL`

> Some combinations of compression properties may not be supported. For example, some implementations may not support different fixed-rate compression rates per plane of a [multi-planar format](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#formats-multiplanar) and will not be able to enable fixed-rate compression for any plane if the requested rates differ.

## See Also

[VK\_EXT\_image\_compression\_control](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_image_compression_control.html), [VkImageCompressionFixedRateFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionFixedRateFlagsEXT.html), [VkImageCompressionFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionFlagsEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
