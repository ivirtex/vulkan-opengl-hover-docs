[**vkCmdSetDepthClampRangeEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDepthClampRangeEXT.html) — Set the viewport depth clamp range dynamically for a command buffer

To [dynamically set](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-dynamic-state) the viewport depth clamp range parameters, call:

```c
// Provided by VK_EXT_depth_clamp_control, VK_EXT_depth_clamp_control with VK_EXT_shader_object
void vkCmdSetDepthClampRangeEXT(
    VkCommandBuffer commandBuffer,
    VkDepthClampModeEXT depthClampMode,
    const VkDepthClampRangeEXT* pDepthClampRange);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `depthClampMode` determines how the clamp range is determined for each viewport.
- `pDepthClampRange` sets the depth clamp range for all viewports if `depthClampMode` is [VK\_DEPTH\_CLAMP\_MODE\_USER\_DEFINED\_RANGE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDepthClampModeEXT.html).

## Description

This command sets the viewport depth clamp range for subsequent drawing commands when drawing using [shader objects](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-objects), or when the graphics pipeline is created with [VK\_DYNAMIC\_STATE\_DEPTH\_CLAMP\_RANGE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) set in [VkPipelineDynamicStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDynamicStateCreateInfo.html)::`pDynamicStates`. Otherwise, this state is specified by the [VkPipelineViewportDepthClampControlCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineViewportDepthClampControlCreateInfoEXT.html)::`depthClampMode` value used to create the currently active pipeline.

### Valid Usage

- If `depthClampMode` is [VK\_DEPTH\_CLAMP\_MODE\_USER\_DEFINED\_RANGE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDepthClampModeEXT.html), then `pDepthClampRange` **must** be a valid pointer to a valid `VkDepthClampRangeEXT` structure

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

vkCmdSetDepthClampRangeEXT is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_EXT\_depth\_clamp\_control](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_depth_clamp_control.html), [VK\_EXT\_shader\_object](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_shader_object.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkDepthClampModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDepthClampModeEXT.html), [VkDepthClampRangeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDepthClampRangeEXT.html)
