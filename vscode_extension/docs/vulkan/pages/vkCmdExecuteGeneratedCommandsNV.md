[**vkCmdExecuteGeneratedCommandsNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdExecuteGeneratedCommandsNV.html) — Generate and execute commands on the device

With `VK_NV_device_generated_commands`, the actual generation of commands as well as their execution on the device is handled as a single action with:

```c
// Provided by VK_NV_device_generated_commands
void vkCmdExecuteGeneratedCommandsNV(
    VkCommandBuffer commandBuffer,
    VkBool32 isPreprocessed,
    const VkGeneratedCommandsInfoNV* pGeneratedCommandsInfo);
```

## Parameters

- `commandBuffer` is the command buffer into which the command is recorded.
- `isPreprocessed` represents whether the input data has already been preprocessed on the device. If it is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html) this command will implicitly trigger the preprocessing step, otherwise not.
- `pGeneratedCommandsInfo` is a pointer to a [VkGeneratedCommandsInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeneratedCommandsInfoNV.html) structure containing parameters affecting the generation of commands.

## Description

If the [VK\_INDIRECT\_COMMANDS\_LAYOUT\_USAGE\_UNORDERED\_SEQUENCES\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutUsageFlagBitsNV.html) flag was used to create the [VkGeneratedCommandsInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeneratedCommandsInfoNV.html)::`indirectCommandsLayout` then the order of execution of individual draws through this command **may** execute in any order, and **may** not necessarily be in the same order as specified in [VkGeneratedCommandsInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeneratedCommandsInfoNV.html)::`pStreams`.

The order of execution of individual dispatches through this command **may** execute in any order and **may** not necessarily be in the same order as specified in [VkGeneratedCommandsInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeneratedCommandsInfoNV.html)::`pStreams`.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdExecuteGeneratedCommandsNV.html#_description)

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Inside
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT, VK\_QUEUE\_GRAPHICS\_BIT
- **Command Type** Action, Indirection

### Conditional Rendering

vkCmdExecuteGeneratedCommandsNV is affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_NV\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_device_generated_commands.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkGeneratedCommandsInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeneratedCommandsInfoNV.html)
