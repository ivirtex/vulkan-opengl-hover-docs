[**vkCmdWaitEvents2**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWaitEvents2.html) — Wait for one or more events

To wait for one or more events to enter the signaled state on a device, call:

```c
// Provided by VK_VERSION_1_3
void vkCmdWaitEvents2(
    VkCommandBuffer commandBuffer,
    uint32_t eventCount,
    const VkEvent* pEvents,
    const VkDependencyInfo* pDependencyInfos);
```

```c
// Provided by VK_KHR_synchronization2
// Equivalent to vkCmdWaitEvents2
void vkCmdWaitEvents2KHR(
    VkCommandBuffer commandBuffer,
    uint32_t eventCount,
    const VkEvent* pEvents,
    const VkDependencyInfo* pDependencyInfos);
```

## Parameters

- `commandBuffer` is the command buffer into which the command is recorded.
- `eventCount` is the length of the `pEvents` array.
- `pEvents` is a pointer to an array of `eventCount` events to wait on.
- `pDependencyInfos` is a pointer to an array of `eventCount` [VkDependencyInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDependencyInfo.html) structures, defining the second [synchronization scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-scopes).

## Description

When `vkCmdWaitEvents2` is submitted to a queue, it inserts memory dependencies according to the elements of `pDependencyInfos` and each corresponding element of `pEvents`. `vkCmdWaitEvents2` **must** not be used to wait on event signal operations occurring on other queues, or signal operations executed by [vkCmdSetEvent](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetEvent.html).

The first [synchronization scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-scopes) and [access scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-access-scopes) of each memory dependency defined by any element i of `pDependencyInfos` are applied to operations that occurred earlier in [submission order](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-submission-order) than the last event signal operation on element i of `pEvents`.

Signal operations for an event at index i are only included if:

- The event was signaled by a [vkCmdSetEvent2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetEvent2.html) command that occurred earlier in [submission order](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-submission-order) with a `dependencyInfo` parameter exactly equal to the element of `pDependencyInfos` at index i; or
- The event was created without [VK\_EVENT\_CREATE\_DEVICE\_ONLY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkEventCreateFlagBits.html), and the first [synchronization scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-scopes) defined by the element of `pDependencyInfos` at index i only includes host operations ([VK\_PIPELINE\_STAGE\_2\_HOST\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)).

The second [synchronization scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-scopes) and [access scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-access-scopes) of each memory dependency defined by any element i of `pDependencyInfos` are applied to operations that occurred later in [submission order](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-submission-order) than `vkCmdWaitEvents2`.

> [vkCmdWaitEvents2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWaitEvents2.html) is used with [vkCmdSetEvent2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetEvent2.html) to define a memory dependency between two sets of action commands, roughly in the same way as pipeline barriers, but split into two commands such that work between the two **may** execute unhindered.

> Applications should be careful to avoid race conditions when using events. There is no direct ordering guarantee between `vkCmdSetEvent2` and [vkCmdResetEvent2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdResetEvent2.html), [vkCmdResetEvent](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdResetEvent.html), or [vkCmdSetEvent](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetEvent.html). Another execution dependency (e.g. a pipeline barrier or semaphore with [VK\_PIPELINE\_STAGE\_2\_ALL\_COMMANDS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)) is needed to prevent such a race condition.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWaitEvents2.html#_description)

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

vkCmdWaitEvents2 is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_KHR\_synchronization2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_synchronization2.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkDependencyInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDependencyInfo.html), [VkEvent](https://docs.vulkan.org/refpages/latest/refpages/source/VkEvent.html)
