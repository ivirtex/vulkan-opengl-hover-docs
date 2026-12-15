[**vkCmdSetDispatchParametersARM**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDispatchParametersARM.html) — Set parameters that affect dispatch commands

To set parameters that affect dispatch commands, call:

```c
// Provided by VK_ARM_scheduling_controls
void vkCmdSetDispatchParametersARM(
    VkCommandBuffer commandBuffer,
    const VkDispatchParametersARM* pDispatchParameters);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `pDispatchParameters` is a pointer to a [VkDispatchParametersARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDispatchParametersARM.html) structure specifying the dispatch parameters to be set.

## Description

Parameters set using `vkCmdSetDispatchParametersARM` affect the following dispatch commands:

- [vkCmdDispatch](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatch.html)
- [vkCmdDispatchBase](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchBase.html)
- [vkCmdDispatchIndirect](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchIndirect.html)

### Valid Usage

- [VkPhysicalDeviceSchedulingControlsPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSchedulingControlsPropertiesARM.html)::`schedulingControlsFlags` **must** contain [VK\_PHYSICAL\_DEVICE\_SCHEDULING\_CONTROLS\_DISPATCH\_PARAMETERS\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSchedulingControlsFlagBitsARM.html)

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Outside
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT
- **Command Type** State

### Conditional Rendering

vkCmdSetDispatchParametersARM is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_ARM\_scheduling\_controls](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_scheduling_controls.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkDispatchParametersARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDispatchParametersARM.html)
