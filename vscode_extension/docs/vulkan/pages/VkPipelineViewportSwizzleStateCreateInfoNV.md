[**VkPipelineViewportSwizzleStateCreateInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineViewportSwizzleStateCreateInfoNV.html) — Structure specifying swizzle applied to primitive clip coordinates

Each primitive sent to a given viewport has a swizzle and **optional** negation applied to its clip coordinates. The swizzle that is applied depends on the viewport index, and is controlled by the `VkPipelineViewportSwizzleStateCreateInfoNV` pipeline state:

```c
// Provided by VK_NV_viewport_swizzle
typedef struct VkPipelineViewportSwizzleStateCreateInfoNV {
    VkStructureType sType;
    const void* pNext;
    VkPipelineViewportSwizzleStateCreateFlagsNV flags;
    uint32_t viewportCount;
    const VkViewportSwizzleNV* pViewportSwizzles;
} VkPipelineViewportSwizzleStateCreateInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is reserved for future use.
- `viewportCount` is the number of viewport swizzles used by the pipeline.
- `pViewportSwizzles` is a pointer to an array of [VkViewportSwizzleNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkViewportSwizzleNV.html) structures, defining the viewport swizzles.

### Valid Usage

- `viewportCount` **must** be greater than or equal to the `viewportCount` set in `VkPipelineViewportStateCreateInfo`

## See Also

[VK\_NV\_viewport\_swizzle](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_viewport_swizzle.html), [VkPipelineViewportSwizzleStateCreateFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineViewportSwizzleStateCreateFlagsNV.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkViewportSwizzleNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkViewportSwizzleNV.html)
