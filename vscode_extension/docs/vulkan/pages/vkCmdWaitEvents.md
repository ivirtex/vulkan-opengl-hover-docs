[**vkCmdWaitEvents**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWaitEvents.html) — Wait for one or more events and insert a set of memory

To wait for one or more events to enter the signaled state on a device, call:

> This functionality is superseded by [vkCmdWaitEvents2](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#vkCmdWaitEvents2). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#deprecation-sync2) for more information.

```c
// Provided by VK_VERSION_1_0
void vkCmdWaitEvents(
    VkCommandBuffer                             commandBuffer,
    uint32_t                                    eventCount,
    const VkEvent*                              pEvents,
    VkPipelineStageFlags                        srcStageMask,
    VkPipelineStageFlags                        dstStageMask,
    uint32_t                                    memoryBarrierCount,
    const VkMemoryBarrier*                      pMemoryBarriers,
    uint32_t                                    bufferMemoryBarrierCount,
    const VkBufferMemoryBarrier*                pBufferMemoryBarriers,
    uint32_t                                    imageMemoryBarrierCount,
    const VkImageMemoryBarrier*                 pImageMemoryBarriers);
```

## Parameters

- `commandBuffer` is the command buffer into which the command is recorded.
- `eventCount` is the length of the `pEvents` array.
- `pEvents` is a pointer to an array of event object handles to wait on.
- `srcStageMask` is a bitmask of [VkPipelineStageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) specifying the [source stage mask](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-pipeline-stages).
- `dstStageMask` is a bitmask of [VkPipelineStageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) specifying the [destination stage mask](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-pipeline-stages).
- `memoryBarrierCount` is the length of the `pMemoryBarriers` array.
- `pMemoryBarriers` is a pointer to an array of [VkMemoryBarrier](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryBarrier.html) structures.
- `bufferMemoryBarrierCount` is the length of the `pBufferMemoryBarriers` array.
- `pBufferMemoryBarriers` is a pointer to an array of [VkBufferMemoryBarrier](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferMemoryBarrier.html) structures.
- `imageMemoryBarrierCount` is the length of the `pImageMemoryBarriers` array.
- `pImageMemoryBarriers` is a pointer to an array of [VkImageMemoryBarrier](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageMemoryBarrier.html) structures.

## Description

`vkCmdWaitEvents` is largely similar to [vkCmdWaitEvents2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWaitEvents2.html), but **can** only wait on signal operations defined by [vkCmdSetEvent](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetEvent.html). As [vkCmdSetEvent](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetEvent.html) does not define any access scopes, `vkCmdWaitEvents` defines the first access scope for each event signal operation in addition to its own access scopes.

> Since [vkCmdSetEvent](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetEvent.html) does not have any dependency information beyond a stage mask, implementations do not have the same opportunity to perform [availability and visibility operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-available-and-visible) or [image layout transitions](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-image-layout-transitions) in advance as they do with [vkCmdSetEvent2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetEvent2.html) and [vkCmdWaitEvents2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWaitEvents2.html).

When `vkCmdWaitEvents` is submitted to a queue, it defines a memory dependency between prior event signal operations on the same queue or the host, and subsequent commands. `vkCmdWaitEvents` **must** not be used to wait on event signal operations occurring on other queues.

The first synchronization scope only includes event signal operations that operate on members of `pEvents`, and the operations that happened-before the event signal operations. Event signal operations performed by [vkCmdSetEvent](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetEvent.html) that occur earlier in [submission order](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-submission-order) are included in the first synchronization scope, if the [logically latest](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-pipeline-stages-order) pipeline stage in their `stageMask` parameter is [logically earlier](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-pipeline-stages-order) than or equal to the [logically latest](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-pipeline-stages-order) pipeline stage in `srcStageMask`. Event signal operations performed by [vkSetEvent](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetEvent.html) are only included in the first synchronization scope if [VK\_PIPELINE\_STAGE\_HOST\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) is included in `srcStageMask`.

The second [synchronization scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-scopes) includes all commands that occur later in [submission order](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-submission-order). The second synchronization scope is limited to operations on the pipeline stages determined by the [destination stage mask](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-pipeline-stages-masks) specified by `dstStageMask`.

The first [access scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-access-scopes) is limited to accesses in the pipeline stages determined by the [source stage mask](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-pipeline-stages-masks) specified by `srcStageMask`. Within that, the first access scope only includes the first access scopes defined by elements of the `pMemoryBarriers`, `pBufferMemoryBarriers` and `pImageMemoryBarriers` arrays, which each define a set of [memory barriers](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-memory-barriers). If no memory barriers are specified, then the first access scope includes no accesses.

The second [access scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-access-scopes) is limited to accesses in the pipeline stages determined by the [destination stage mask](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-pipeline-stages-masks) specified by `dstStageMask`. Within that, the second access scope only includes the second access scopes defined by elements of the `pMemoryBarriers`, `pBufferMemoryBarriers` and `pImageMemoryBarriers` arrays, which each define a set of [memory barriers](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-memory-barriers). If no memory barriers are specified, then the second access scope includes no accesses.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWaitEvents.html#_description)

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Both
- **Video Coding Scope** Both
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT, VK\_QUEUE\_GRAPHICS\_BIT, VK\_QUEUE\_VIDEO\_DECODE\_BIT\_KHR, VK\_QUEUE\_VIDEO\_ENCODE\_BIT\_KHR
- **Command Type** Synchronization

### Conditional Rendering

vkCmdWaitEvents is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkBufferMemoryBarrier](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferMemoryBarrier.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkEvent](https://docs.vulkan.org/refpages/latest/refpages/source/VkEvent.html), [VkImageMemoryBarrier](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageMemoryBarrier.html), [VkMemoryBarrier](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryBarrier.html), [VkPipelineStageFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlags.html)
