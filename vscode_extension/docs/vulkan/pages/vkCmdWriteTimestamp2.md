[**vkCmdWriteTimestamp2**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteTimestamp2.html) — Write a device timestamp into a query object

To request a timestamp and write the value to memory, call:

```c
// Provided by VK_VERSION_1_3
void vkCmdWriteTimestamp2(
    VkCommandBuffer commandBuffer,
    VkPipelineStageFlags2 stage,
    VkQueryPool queryPool,
    uint32_t query);
```

```c
// Provided by VK_KHR_synchronization2
// Equivalent to vkCmdWriteTimestamp2
void vkCmdWriteTimestamp2KHR(
    VkCommandBuffer commandBuffer,
    VkPipelineStageFlags2 stage,
    VkQueryPool queryPool,
    uint32_t query);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `stage` specifies a stage of the pipeline.
- `queryPool` is the query pool that will manage the timestamp.
- `query` is the query within the query pool that will contain the timestamp.

## Description

When `vkCmdWriteTimestamp2` is submitted to a queue, it defines an execution dependency on commands that were submitted before it, and writes a timestamp to a query pool.

The first [synchronization scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-scopes) includes all commands that occur earlier in [submission order](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-submission-order). The synchronization scope is limited to operations on the pipeline stage specified by `stage`.

The second [synchronization scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-scopes) includes only the timestamp write operation.

> Implementations may write the timestamp at any stage that is [logically later](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-pipeline-stages-order) than `stage`.

Any timestamp write that [happens-after](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-execution) another timestamp write in the same submission **must** not have a lower value unless its value overflows the maximum supported integer bit width of the query. If `VK_KHR_calibrated_timestamps` or `VK_EXT_calibrated_timestamps` is enabled, this extends to timestamp writes across all submissions on the same logical device: any timestamp write that [happens-after](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-execution) another **must** not have a lower value unless its value overflows the maximum supported integer bit width of the query. Timestamps written by this command **must** be in the [VK\_TIME\_DOMAIN\_DEVICE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkTimeDomainEXT.html) [time domain](https://docs.vulkan.org/refpages/latest/refpages/source/VkTimeDomainKHR.html). If an overflow occurs, the timestamp value **must** wrap back to zero.

If `vkCmdWriteTimestamp2` is called while executing a render pass instance that has multiview enabled, the timestamp uses N consecutive query indices in the query pool (starting at `query`) where N is the number of bits set in the view mask of the subpass or dynamic render pass the command is executed in. The resulting query values are determined by an implementation-dependent choice of one of the following behaviors:

- The first query is a timestamp value and (if more than one bit is set in the view mask) zero is written to the remaining queries.
- All N queries are timestamp values.

Either way, if two timestamps are written in the same subpass or dynamic render pass with multiview enabled, each of the N consecutive queries written for a timestamp **must** not have a lower value than the queries with corresponding indices written by the timestamp that happens-before unless the value overflows the maximum supported integer bit width of the query.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteTimestamp2.html#_description)

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Both
- **Video Coding Scope** Both
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT, VK\_QUEUE\_GRAPHICS\_BIT, VK\_QUEUE\_TRANSFER\_BIT, VK\_QUEUE\_VIDEO\_DECODE\_BIT\_KHR, VK\_QUEUE\_VIDEO\_ENCODE\_BIT\_KHR
- **Command Type** Action

### Conditional Rendering

vkCmdWriteTimestamp2 is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_KHR\_synchronization2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_synchronization2.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkPipelineStageFlags2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlags2.html), [VkQueryPool](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPool.html)
