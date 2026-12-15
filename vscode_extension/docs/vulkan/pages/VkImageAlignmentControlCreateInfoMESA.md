[**VkImageAlignmentControlCreateInfoMESA**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAlignmentControlCreateInfoMESA.html) — Specify image alignment

If the `pNext` list of [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html) includes a `VkImageAlignmentControlCreateInfoMESA` structure, then that structure describes desired alignment for this image.

The `VkImageAlignmentControlCreateInfoMESA` structure is defined as:

```c
// Provided by VK_MESA_image_alignment_control
typedef struct VkImageAlignmentControlCreateInfoMESA {
    VkStructureType sType;
    const void* pNext;
    uint32_t maximumRequestedAlignment;
} VkImageAlignmentControlCreateInfoMESA;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `maximumRequestedAlignment` specifies the maximum alignment for the image.

## Description

If `maximumRequestedAlignment` is not 0, the implementation **should** choose an image memory layout that requires an alignment no larger than `maximumRequestedAlignment` as reported in [VkMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryRequirements.html)::`alignment`. If such a layout does not exist for the given image creation parameters, the implementation **should** return the smallest alignment which is supported in [VkMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryRequirements.html).

If an implementation needs to disable image compression for `maximumRequestedAlignment` to be honored - where a larger alignment would enable image compression - the implementation **should** not use `maximumRequestedAlignment`, and **should** return the smallest alignment which does not compromise compression. If the [`imageCompressionControl`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-imageCompressionControl) feature is enabled, the application **can** chain a [VkImageCompressionControlEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionControlEXT.html) with [VK\_IMAGE\_COMPRESSION\_DISABLED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionFlagBitsEXT.html). In this case, image compression considerations **should** not apply when the implementation decides alignment.

### Valid Usage

- If `maximumRequestedAlignment` is not 0, `maximumRequestedAlignment` **must** be a power of two
- If `maximumRequestedAlignment` is not 0, the bitwise-and of `maximumRequestedAlignment` and [`supportedImageAlignmentMask`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-supportedImageAlignmentMask) **must** be non-zero
- [`imageAlignmentControl`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-imageAlignmentControl) **must** be enabled

## See Also

[VK\_MESA\_image\_alignment\_control](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MESA_image_alignment_control.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
