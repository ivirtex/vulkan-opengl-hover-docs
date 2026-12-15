[**VkSparseImageFormatFlagBits**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageFormatFlagBits.html) — Bitmask specifying additional information about a sparse image resource

Bits which **may** be set in [VkSparseImageFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageFormatProperties.html)::`flags`, specifying additional information about the sparse resource, are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkSparseImageFormatFlagBits {
    VK_SPARSE_IMAGE_FORMAT_SINGLE_MIPTAIL_BIT = 0x00000001,
    VK_SPARSE_IMAGE_FORMAT_ALIGNED_MIP_SIZE_BIT = 0x00000002,
    VK_SPARSE_IMAGE_FORMAT_NONSTANDARD_BLOCK_SIZE_BIT = 0x00000004,
} VkSparseImageFormatFlagBits;
```

## Description

- [VK\_SPARSE\_IMAGE\_FORMAT\_SINGLE\_MIPTAIL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageFormatFlagBits.html) specifies that the image uses a single mip tail region for all array layers.
- [VK\_SPARSE\_IMAGE\_FORMAT\_ALIGNED\_MIP\_SIZE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageFormatFlagBits.html) specifies that the first mip level whose dimensions are not integer multiples of the corresponding dimensions of the sparse image block begins the mip tail region.
- [VK\_SPARSE\_IMAGE\_FORMAT\_NONSTANDARD\_BLOCK\_SIZE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageFormatFlagBits.html) specifies that the image uses non-standard sparse image block dimensions, and the `imageGranularity` values do not match the standard sparse image block dimensions for the given format.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkSparseImageFormatFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageFormatFlags.html)
