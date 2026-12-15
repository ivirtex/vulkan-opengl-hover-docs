[**VkCommandBufferInheritanceInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferInheritanceInfo.html) — Structure specifying command buffer inheritance information

If the command buffer is a secondary command buffer, then the `VkCommandBufferInheritanceInfo` structure defines any state that will be inherited from the primary command buffer:

```c
// Provided by VK_VERSION_1_0
typedef struct VkCommandBufferInheritanceInfo {
    VkStructureType sType;
    const void* pNext;
    VkRenderPass renderPass;
    uint32_t subpass;
    VkFramebuffer framebuffer;
    VkBool32 occlusionQueryEnable;
    VkQueryControlFlags queryFlags;
    VkQueryPipelineStatisticFlags pipelineStatistics;
} VkCommandBufferInheritanceInfo;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `renderPass` is a [VkRenderPass](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPass.html) object defining which render passes the `VkCommandBuffer` will be [compatible](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-compatibility) with and **can** be executed within.
- `subpass` is the index of the subpass within the render pass instance that the `VkCommandBuffer` will be executed within.
- `framebuffer` **can** refer to the [VkFramebuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkFramebuffer.html) object that the `VkCommandBuffer` will be rendering to if it is executed within a render pass instance. It **can** be [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html) if the framebuffer is not known.

  > Specifying the exact framebuffer that the secondary command buffer will be executed with **may** result in better performance at command buffer execution time.
- `occlusionQueryEnable` specifies whether the command buffer **can** be executed while an occlusion query is active in the primary command buffer. If this is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), then this command buffer **can** be executed whether the primary command buffer has an occlusion query active or not. If this is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), then the primary command buffer **must** not have an occlusion query active.
- `queryFlags` specifies the query flags that **can** be used by an active occlusion query in the primary command buffer when this secondary command buffer is executed. If this value includes the [VK\_QUERY\_CONTROL\_PRECISE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryControlFlagBits.html) bit, then the active query **can** return boolean results or actual sample counts. If this bit is not set, then the active query **must** not use the [VK\_QUERY\_CONTROL\_PRECISE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryControlFlagBits.html) bit.
- `pipelineStatistics` is a bitmask of [VkQueryPipelineStatisticFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPipelineStatisticFlagBits.html) specifying the set of pipeline statistics that **can** be counted by an active query in the primary command buffer when this secondary command buffer is executed. If this value includes a given bit, then this command buffer **can** be executed whether the primary command buffer has a pipeline statistics query active that includes this bit or not. If this value excludes a given bit, then the active pipeline statistics query **must** not be from a query pool that counts that statistic.

## Description

If the [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html) will not be executed within a render pass instance, or if the render pass instance was begun with [vkCmdBeginRendering](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginRendering.html), `renderPass`, `subpass`, and `framebuffer` are ignored.

### Valid Usage

- If the [`inheritedQueries`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-inheritedQueries) feature is not enabled, `occlusionQueryEnable` **must** be [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html)
- If the [`inheritedQueries`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-inheritedQueries) feature is enabled, `queryFlags` **must** be a valid combination of [VkQueryControlFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryControlFlagBits.html) values
- If the [`inheritedQueries`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-inheritedQueries) feature is not enabled, `queryFlags` **must** be `0`
- If the [`pipelineStatisticsQuery`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-pipelineStatisticsQuery) feature is enabled, `pipelineStatistics` **must** be a valid combination of [VkQueryPipelineStatisticFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPipelineStatisticFlagBits.html) values
- If the [`pipelineStatisticsQuery`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-pipelineStatisticsQuery) feature is not enabled, `pipelineStatistics` **must** be `0`

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkCommandBufferBeginInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferBeginInfo.html), [VkFramebuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkFramebuffer.html), [VkQueryControlFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryControlFlags.html), [VkQueryPipelineStatisticFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPipelineStatisticFlags.html), [VkRenderPass](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPass.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
