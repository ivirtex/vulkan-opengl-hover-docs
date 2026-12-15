[**VkPipelineColorBlendAdvancedStateCreateInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineColorBlendAdvancedStateCreateInfoEXT.html) — Structure specifying parameters that affect advanced blend operations

If the `pNext` chain of [VkPipelineColorBlendStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineColorBlendStateCreateInfo.html) includes a `VkPipelineColorBlendAdvancedStateCreateInfoEXT` structure, then that structure includes parameters that affect advanced blend operations.

The `VkPipelineColorBlendAdvancedStateCreateInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_blend_operation_advanced
typedef struct VkPipelineColorBlendAdvancedStateCreateInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkBool32 srcPremultiplied;
    VkBool32 dstPremultiplied;
    VkBlendOverlapEXT blendOverlap;
} VkPipelineColorBlendAdvancedStateCreateInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `srcPremultiplied` specifies whether the source color of the blend operation is treated as premultiplied.
- `dstPremultiplied` specifies whether the destination color of the blend operation is treated as premultiplied.
- `blendOverlap` is a [VkBlendOverlapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOverlapEXT.html) value specifying how the source and destination sample’s coverage is correlated.

## Description

If this structure is not present, `srcPremultiplied` and `dstPremultiplied` are both considered to be [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), and `blendOverlap` is considered to be [VK\_BLEND\_OVERLAP\_UNCORRELATED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOverlapEXT.html).

### Valid Usage

- If the [non-premultiplied source color](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-advancedBlendNonPremultipliedSrcColor) property is not supported, `srcPremultiplied` **must** be [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html)
- If the [non-premultiplied destination color](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-advancedBlendNonPremultipliedDstColor) property is not supported, `dstPremultiplied` **must** be [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html)
- If the [correlated overlap](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-advancedBlendCorrelatedOverlap) property is not supported, `blendOverlap` **must** be [VK\_BLEND\_OVERLAP\_UNCORRELATED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOverlapEXT.html)

## See Also

[VK\_EXT\_blend\_operation\_advanced](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_blend_operation_advanced.html), [VkBlendOverlapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOverlapEXT.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
