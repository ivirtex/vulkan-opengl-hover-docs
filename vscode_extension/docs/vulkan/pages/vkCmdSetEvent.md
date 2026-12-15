[**vkCmdSetEvent**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetEvent.html) — Set an event object to signaled state

To set the state of an event to signaled from a device, call:

> This functionality is superseded by [vkCmdSetEvent2](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#vkCmdSetEvent2). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#deprecation-sync2) for more information.

```c
// Provided by VK_VERSION_1_0
void vkCmdSetEvent(
    VkCommandBuffer                             commandBuffer,
    VkEvent                                     event,
    VkPipelineStageFlags                        stageMask);
```

## Parameters

- `commandBuffer` is the command buffer into which the command is recorded.
- `event` is the event that will be signaled.
- `stageMask` specifies the [source stage mask](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-pipeline-stages) used to determine the first [synchronization scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-scopes).

## Description

`vkCmdSetEvent` behaves identically to [vkCmdSetEvent2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetEvent2.html), except that it does not define an access scope, and **must** only be used with [vkCmdWaitEvents](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWaitEvents.html), not [vkCmdWaitEvents2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWaitEvents2.html).

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetEvent.html#_description)

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Outside
- **Video Coding Scope** Both
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT, VK\_QUEUE\_GRAPHICS\_BIT, VK\_QUEUE\_VIDEO\_DECODE\_BIT\_KHR, VK\_QUEUE\_VIDEO\_ENCODE\_BIT\_KHR
- **Command Type** Synchronization

### Conditional Rendering

vkCmdSetEvent is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkEvent](https://docs.vulkan.org/refpages/latest/refpages/source/VkEvent.html), [VkPipelineStageFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlags.html)
