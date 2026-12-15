[**VkPipelineViewportExclusiveScissorStateCreateInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineViewportExclusiveScissorStateCreateInfoNV.html) — Structure specifying parameters controlling exclusive scissor testing

The `VkPipelineViewportExclusiveScissorStateCreateInfoNV` structure is defined as:

```c
// Provided by VK_NV_scissor_exclusive
typedef struct VkPipelineViewportExclusiveScissorStateCreateInfoNV {
    VkStructureType sType;
    const void* pNext;
    uint32_t exclusiveScissorCount;
    const VkRect2D* pExclusiveScissors;
} VkPipelineViewportExclusiveScissorStateCreateInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `exclusiveScissorCount` is the number of exclusive scissor rectangles.
- `pExclusiveScissors` is a pointer to an array of [VkRect2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkRect2D.html) structures defining exclusive scissor rectangles.

## Description

If the [VK\_DYNAMIC\_STATE\_EXCLUSIVE\_SCISSOR\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) dynamic state is enabled for a pipeline, the `pExclusiveScissors` member is ignored.

When this structure is included in the `pNext` chain of [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html), it defines parameters of the exclusive scissor test. If this structure is not included in the `pNext` chain, it is equivalent to specifying this structure with an `exclusiveScissorCount` of `0`.

### Valid Usage

- If the [`multiViewport`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-multiViewport) feature is not enabled, `exclusiveScissorCount` **must** be `0` or `1`
- `exclusiveScissorCount` **must** be less than or equal to `VkPhysicalDeviceLimits`::`maxViewports`
- `exclusiveScissorCount` **must** be `0` or greater than or equal to the `viewportCount` member of [VkPipelineViewportStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineViewportStateCreateInfo.html)

## See Also

[VK\_NV\_scissor\_exclusive](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_scissor_exclusive.html), [VkRect2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkRect2D.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
