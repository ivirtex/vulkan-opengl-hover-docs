[**vkCmdEndQuery**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndQuery.html) — Ends a query

To end a query after the set of desired commands is recorded, call:

```c
// Provided by VK_VERSION_1_0
void vkCmdEndQuery(
    VkCommandBuffer commandBuffer,
    VkQueryPool queryPool,
    uint32_t query);
```

## Parameters

- `commandBuffer` is the command buffer into which this command will be recorded.
- `queryPool` is the query pool that is managing the results of the query.
- `query` is the query index within the query pool where the result is stored.

## Description

The command completes the query in `queryPool` identified by `query`, and marks it as available.

This command defines an execution dependency between other query commands that reference the same query.

The first [synchronization scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-scopes) includes all commands which reference the queries in `queryPool` indicated by `query` that occur earlier in [submission order](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-submission-order).

The second [synchronization scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-scopes) includes only the operation of this command.

If the `queryType` of the pool is [VK\_QUERY\_TYPE\_TIME\_ELAPSED\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html), this command also defines an execution dependency on commands that were submitted before it, and ending the timer.

The first synchronization scope includes all commands that occur earlier in submission order.

The second synchronization scope includes only the ending of the timer.

Calling `vkCmdEndQuery` is equivalent to calling [vkCmdEndQueryIndexedEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndQueryIndexedEXT.html) with the `index` parameter set to zero.

### Valid Usage

- All queries used by the command **must** be [active](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#queries-operation-active)
- `query` **must** be less than the number of queries in `queryPool`
- `commandBuffer` **must** not be a protected command buffer
- If `vkCmdEndQuery` is called within a render pass instance, the sum of `query` and the number of bits set in the current subpass’s view mask **must** be less than or equal to the number of queries in `queryPool`
- If `queryPool` was created with a `queryType` of [VK\_QUERY\_TYPE\_PERFORMANCE\_QUERY\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html) and one or more of the counters used to create `queryPool` was [VK\_PERFORMANCE\_COUNTER\_SCOPE\_COMMAND\_BUFFER\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterScopeKHR.html), the [vkCmdEndQuery](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndQuery.html) **must** be the last recorded command in `commandBuffer`
- If `queryPool` was created with a `queryType` of [VK\_QUERY\_TYPE\_PERFORMANCE\_QUERY\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html) and one or more of the counters used to create `queryPool` was [VK\_PERFORMANCE\_COUNTER\_SCOPE\_RENDER\_PASS\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterScopeKHR.html), the [vkCmdEndQuery](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndQuery.html) **must** not be recorded within a render pass instance

<!--THE END-->

- If called within a subpass of a render pass instance, the corresponding `vkCmdBeginQuery`* command **must** have been called previously within the same subpass
- This command **must** not be recorded when [per-tile execution model](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-per-tile-execution-model) is enabled

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Both
- **Video Coding Scope** Both
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT, VK\_QUEUE\_GRAPHICS\_BIT, VK\_QUEUE\_VIDEO\_DECODE\_BIT\_KHR, VK\_QUEUE\_VIDEO\_ENCODE\_BIT\_KHR
- **Command Type** Action, State

### Conditional Rendering

vkCmdEndQuery is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkQueryPool](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPool.html), [vkCmdBeginQuery](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginQuery.html), [vkCmdBeginQueryIndexedEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginQueryIndexedEXT.html), [vkCmdEndQueryIndexedEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndQueryIndexedEXT.html)
