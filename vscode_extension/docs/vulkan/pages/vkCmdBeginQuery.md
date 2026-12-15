[**vkCmdBeginQuery**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginQuery.html) — Begin a query

To begin a query, call:

```c
// Provided by VK_VERSION_1_0
void vkCmdBeginQuery(
    VkCommandBuffer commandBuffer,
    VkQueryPool queryPool,
    uint32_t query,
    VkQueryControlFlags flags);
```

## Parameters

- `commandBuffer` is the command buffer into which this command will be recorded.
- `queryPool` is the query pool that will manage the results of the query.
- `query` is the query index within the query pool that will contain the results.
- `flags` is a bitmask of [VkQueryControlFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryControlFlagBits.html) specifying constraints on the types of queries that **can** be performed.

## Description

If the `queryType` of the pool is [VK\_QUERY\_TYPE\_OCCLUSION](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html) and `flags` contains [VK\_QUERY\_CONTROL\_PRECISE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryControlFlagBits.html), an implementation **must** return a result that matches the actual number of samples passed. This is described in more detail in [Occlusion Queries](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#queries-occlusion).

Calling `vkCmdBeginQuery` is equivalent to calling [vkCmdBeginQueryIndexedEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginQueryIndexedEXT.html) with the `index` parameter set to zero.

After beginning a query, that query is considered *active* within the command buffer it was called in until that same query is ended. Queries active in a primary command buffer when secondary command buffers are executed are considered active for those secondary command buffers.

Furthermore, if the query is started within a video coding scope, the following command buffer states are initialized for the query type:

- The *active query index* is set to the value specified by `query`.
- The *last activatable query index* is also set to the value specified by `query`.

Each [video coding operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-coding) stores a result to the query corresponding to the current active query index, followed by incrementing the active query index. If the active query index gets incremented past the last activatable query index, issuing any further video coding operations results in undefined behavior.

> In practice, this means that currently no more than a single video coding operation **must** be issued between a begin and end query pair.

This command defines an execution dependency between other query commands that reference the same query.

The first [synchronization scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-scopes) includes all commands which reference the queries in `queryPool` indicated by `query` that occur earlier in [submission order](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-submission-order).

The second [synchronization scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-scopes) includes all commands which reference the queries in `queryPool` indicated by `query` that occur later in [submission order](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-submission-order).

The operation of this command happens after the first scope and happens before the second scope.

If the `queryType` of the pool is [VK\_QUERY\_TYPE\_TIME\_ELAPSED\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html), this command also defines an execution dependency on commands that were submitted before it, and starting the timer.

The first synchronization scope includes all commands that occur earlier in submission order.

The second synchronization scope includes only the starting of the timer.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginQuery.html#_description)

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

vkCmdBeginQuery is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkQueryControlFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryControlFlags.html), [VkQueryPool](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPool.html), [vkCmdBeginQueryIndexedEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginQueryIndexedEXT.html), [vkCmdEndQuery](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndQuery.html), [vkCmdEndQueryIndexedEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndQueryIndexedEXT.html)
