[**vkCmdSetDepthBias2EXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDepthBias2EXT.html) — Set depth bias factors and clamp dynamically for a command buffer

To [dynamically set](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-dynamic-state) the depth bias parameters, call:

```c
// Provided by VK_EXT_depth_bias_control
void vkCmdSetDepthBias2EXT(
    VkCommandBuffer commandBuffer,
    const VkDepthBiasInfoEXT* pDepthBiasInfo);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `pDepthBiasInfo` is a pointer to a [VkDepthBiasInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDepthBiasInfoEXT.html) structure specifying depth bias parameters.

## Description

This command is functionally identical to [vkCmdSetDepthBias](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDepthBias.html), but includes extensible sub-structures that include `sType` and `pNext` parameters, allowing them to be more easily extended.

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

vkCmdSetDepthBias2EXT is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_EXT\_depth\_bias\_control](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_depth_bias_control.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkDepthBiasInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDepthBiasInfoEXT.html)
