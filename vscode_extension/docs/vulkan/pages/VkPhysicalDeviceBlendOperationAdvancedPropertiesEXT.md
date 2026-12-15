[**VkPhysicalDeviceBlendOperationAdvancedPropertiesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceBlendOperationAdvancedPropertiesEXT.html) — Structure describing advanced blending limits that can be supported by an implementation

The `VkPhysicalDeviceBlendOperationAdvancedPropertiesEXT` structure is defined as:

```c
// Provided by VK_EXT_blend_operation_advanced
typedef struct VkPhysicalDeviceBlendOperationAdvancedPropertiesEXT {
    VkStructureType sType;
    void* pNext;
    uint32_t advancedBlendMaxColorAttachments;
    VkBool32 advancedBlendIndependentBlend;
    VkBool32 advancedBlendNonPremultipliedSrcColor;
    VkBool32 advancedBlendNonPremultipliedDstColor;
    VkBool32 advancedBlendCorrelatedOverlap;
    VkBool32 advancedBlendAllOperations;
} VkPhysicalDeviceBlendOperationAdvancedPropertiesEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `advancedBlendMaxColorAttachments` is one greater than the highest color attachment index that **can** be used in a render pass instance, for a pipeline that uses an [advanced blend operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#framebuffer-blend-advanced).
- `advancedBlendIndependentBlend` specifies whether advanced blend operations **can** vary per-attachment.
- `advancedBlendNonPremultipliedSrcColor` specifies whether the source color **can** be treated as non-premultiplied. If this is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), then [VkPipelineColorBlendAdvancedStateCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineColorBlendAdvancedStateCreateInfoEXT.html)::`srcPremultiplied` **must** be [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html).
- `advancedBlendNonPremultipliedDstColor` specifies whether the destination color **can** be treated as non-premultiplied. If this is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), then [VkPipelineColorBlendAdvancedStateCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineColorBlendAdvancedStateCreateInfoEXT.html)::`dstPremultiplied` **must** be [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html).
- `advancedBlendCorrelatedOverlap` specifies whether the overlap mode **can** be treated as correlated. If this is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), then [VkPipelineColorBlendAdvancedStateCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineColorBlendAdvancedStateCreateInfoEXT.html)::`blendOverlap` **must** be [VK\_BLEND\_OVERLAP\_UNCORRELATED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOverlapEXT.html).
- `advancedBlendAllOperations` specifies whether all advanced blend operation enums are supported. See the valid usage of [VkPipelineColorBlendAttachmentState](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineColorBlendAttachmentState.html).

## Description

If the `VkPhysicalDeviceBlendOperationAdvancedPropertiesEXT` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

## See Also

[VK\_EXT\_blend\_operation\_advanced](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_blend_operation_advanced.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
