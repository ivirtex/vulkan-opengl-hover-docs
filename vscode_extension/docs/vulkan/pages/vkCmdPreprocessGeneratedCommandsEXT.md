[**vkCmdPreprocessGeneratedCommandsEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdPreprocessGeneratedCommandsEXT.html) — Performs preprocessing for generated commands

Commands **can** be preprocessed prior to execution using the following command:

```c
// Provided by VK_EXT_device_generated_commands
void vkCmdPreprocessGeneratedCommandsEXT(
    VkCommandBuffer commandBuffer,
    const VkGeneratedCommandsInfoEXT* pGeneratedCommandsInfo,
    VkCommandBuffer stateCommandBuffer);
```

## Parameters

- `commandBuffer` is the command buffer which does the preprocessing.
- `pGeneratedCommandsInfo` is a pointer to a [VkGeneratedCommandsInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeneratedCommandsInfoEXT.html) structure containing parameters affecting the preprocessing step.
- `stateCommandBuffer` is a command buffer from which to snapshot current states affecting the preprocessing step. When a graphics action command token is used, graphics state is snapshotted. When a compute action command token is used, compute state is snapshotted. When a ray tracing action command token is used, ray tracing state is snapshotted. It can be deleted at any time after this command has been recorded.

## Description

> `stateCommandBuffer` access is not synchronized by the driver, meaning that this command buffer **must** not be modified between threads in an unsafe manner.

### Valid Usage

- `commandBuffer` **must** not be a protected command buffer
- `pGeneratedCommandsInfo`’s `indirectCommandsLayout` **must** have been created with the [VK\_INDIRECT\_COMMANDS\_LAYOUT\_USAGE\_EXPLICIT\_PREPROCESS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutUsageFlagBitsEXT.html) bit set
- If the token sequence of the passed [VkGeneratedCommandsInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeneratedCommandsInfoEXT.html)::`indirectCommandsLayout` contains a [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_EXECUTION\_SET\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html) token, the initial shader state of [VkGeneratedCommandsInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeneratedCommandsInfoEXT.html)::`indirectExecutionSet` **must** be bound on `stateCommandBuffer`
- `stateCommandBuffer` **must** be in the recording state
- The [`VkPhysicalDeviceDeviceGeneratedCommandsFeaturesEXT`::`deviceGeneratedCommands`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-deviceGeneratedCommands) feature **must** be enabled
- Only stages specified in [VkPhysicalDeviceDeviceGeneratedCommandsPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDeviceGeneratedCommandsPropertiesEXT.html)::`supportedIndirectCommandsShaderStages` **can** be set in `pGeneratedCommandsInfo->shaderStages`

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to `stateCommandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary
- **Render Pass Scope** Outside
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT, VK\_QUEUE\_GRAPHICS\_BIT
- **Command Type** Action

### Conditional Rendering

vkCmdPreprocessGeneratedCommandsEXT is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_EXT\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_generated_commands.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkGeneratedCommandsInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeneratedCommandsInfoEXT.html)
