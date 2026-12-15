[**VkCommandBufferInheritanceConditionalRenderingInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferInheritanceConditionalRenderingInfoEXT.html) — Structure specifying command buffer inheritance information

If the `pNext` chain of [VkCommandBufferInheritanceInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferInheritanceInfo.html) includes a `VkCommandBufferInheritanceConditionalRenderingInfoEXT` structure, then that structure controls whether a command buffer **can** be executed while conditional rendering is [active](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#active-conditional-rendering) in the primary command buffer.

The `VkCommandBufferInheritanceConditionalRenderingInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_conditional_rendering
typedef struct VkCommandBufferInheritanceConditionalRenderingInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkBool32 conditionalRenderingEnable;
} VkCommandBufferInheritanceConditionalRenderingInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `conditionalRenderingEnable` specifies whether the command buffer **can** be executed while conditional rendering is active in the primary command buffer. If this is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), then this command buffer **can** be executed whether the primary command buffer has active conditional rendering or not. If this is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), then the primary command buffer **must** not have conditional rendering active.

## Description

If this structure is not present, the behavior is as if `conditionalRenderingEnable` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html).

### Valid Usage

- If the [`inheritedConditionalRendering`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-inheritedConditionalRendering) feature is not enabled, `conditionalRenderingEnable` **must** be [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html)

## See Also

[VK\_EXT\_conditional\_rendering](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_conditional_rendering.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
