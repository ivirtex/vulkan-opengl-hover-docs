[**vkCmdBeginQueryIndexedEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginQueryIndexedEXT.html) — Begin an indexed query

To begin an indexed query, call:

```c
// Provided by VK_EXT_transform_feedback
void vkCmdBeginQueryIndexedEXT(
    VkCommandBuffer commandBuffer,
    VkQueryPool queryPool,
    uint32_t query,
    VkQueryControlFlags flags,
    uint32_t index);
```

## Parameters

- `commandBuffer` is the command buffer into which this command will be recorded.
- `queryPool` is the query pool that will manage the results of the query.
- `query` is the query index within the query pool that will contain the results.
- `flags` is a bitmask of [VkQueryControlFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryControlFlagBits.html) specifying constraints on the types of queries that **can** be performed.
- `index` is the query type specific index. When the query type is [VK\_QUERY\_TYPE\_TRANSFORM\_FEEDBACK\_STREAM\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html) or [VK\_QUERY\_TYPE\_PRIMITIVES\_GENERATED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html), the index represents the vertex stream.

## Description

The `vkCmdBeginQueryIndexedEXT` command operates the same as the [vkCmdBeginQuery](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginQuery.html) command, except that it also accepts a query type specific `index` parameter.

This command defines an execution dependency between other query commands that reference the same query index.

The first [synchronization scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-scopes) includes all commands which reference the queries in `queryPool` indicated by `query` and `index` that occur earlier in [submission order](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-submission-order).

The second [synchronization scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-scopes) includes all commands which reference the queries in `queryPool` indicated by `query` and `index` that occur later in [submission order](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-submission-order).

The operation of this command happens after the first scope and happens before the second scope.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginQueryIndexedEXT.html#_description)

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Both
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT, VK\_QUEUE\_GRAPHICS\_BIT, VK\_QUEUE\_VIDEO\_DECODE\_BIT\_KHR, VK\_QUEUE\_VIDEO\_ENCODE\_BIT\_KHR
- **Command Type** Action, State

### Conditional Rendering

vkCmdBeginQueryIndexedEXT is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_EXT\_transform\_feedback](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_transform_feedback.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkQueryControlFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryControlFlags.html), [VkQueryPool](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPool.html), [vkCmdBeginQuery](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginQuery.html), [vkCmdEndQuery](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndQuery.html), [vkCmdEndQueryIndexedEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndQueryIndexedEXT.html)
