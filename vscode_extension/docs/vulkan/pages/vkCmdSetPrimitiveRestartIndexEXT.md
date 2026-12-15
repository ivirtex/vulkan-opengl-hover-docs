[**vkCmdSetPrimitiveRestartIndexEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetPrimitiveRestartIndexEXT.html) — Set primitive assembly restart index dynamically for a command buffer

To [dynamically control](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-dynamic-state) which special vertex index value is treated as restarting the assembly of primitives, call:

```c
// Provided by VK_EXT_primitive_restart_index
void vkCmdSetPrimitiveRestartIndexEXT(
    VkCommandBuffer commandBuffer,
    uint32_t primitiveRestartIndex);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `primitiveRestartIndex` controls which special vertex index value is treated as restarting the assembly of primitives. This overrides the default restart index value as defined as part of the description of the [VkPipelineInputAssemblyStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineInputAssemblyStateCreateInfo.html)::`primitiveRestartEnable` state. Default values are applied when binding an index buffer.

## Description

This command sets a custom primitive restart index for subsequent drawing commands. Binding an index buffer invalidates the custom index value.

### Valid Usage

- The [`primitiveRestartIndex`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-primitiveRestartIndex) feature **must** be enabled

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Both
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_GRAPHICS\_BIT
- **Command Type** State

### Conditional Rendering

vkCmdSetPrimitiveRestartIndexEXT is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_EXT\_primitive\_restart\_index](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_primitive_restart_index.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html)
