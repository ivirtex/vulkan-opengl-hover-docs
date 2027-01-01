[**vkCmdSetRasterizationStreamEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetRasterizationStreamEXT.html) — Specify the rasterization stream dynamically for a command buffer

To [dynamically set](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-dynamic-state) the `rasterizationStream` state, call:

> This functionality is superseded by [VK\_EXT\_transform\_feedback](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_transform_feedback.html). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-transform-feedback) for more information.

```c
// Provided by VK_EXT_extended_dynamic_state3 with VK_EXT_transform_feedback, VK_EXT_shader_object with VK_EXT_transform_feedback
void vkCmdSetRasterizationStreamEXT(
    VkCommandBuffer                             commandBuffer,
    uint32_t                                    rasterizationStream);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `rasterizationStream` specifies the `rasterizationStream` state.

## Description

This command sets the `rasterizationStream` state for subsequent drawing commands when drawing using [shader objects](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-objects), or when the graphics pipeline is created with [VK\_DYNAMIC\_STATE\_RASTERIZATION\_STREAM\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) set in [VkPipelineDynamicStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDynamicStateCreateInfo.html)::`pDynamicStates`. Otherwise, this state is specified by the [VkPipelineRasterizationStateStreamCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationStateStreamCreateInfoEXT.html)::`rasterizationStream` value used to create the currently active pipeline.

### Valid Usage

- At least one of the following **must** be true:

  - The [`extendedDynamicState3RasterizationStream`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-extendedDynamicState3RasterizationStream) feature is enabled
  - The [`shaderObject`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderObject) feature is enabled
- The [`transformFeedback`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-transformFeedback) feature **must** be enabled
- `rasterizationStream` **must** be less than [VkPhysicalDeviceTransformFeedbackPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceTransformFeedbackPropertiesEXT.html)::`maxTransformFeedbackStreams`
- `rasterizationStream` **must** be zero if `VkPhysicalDeviceTransformFeedbackPropertiesEXT`::`transformFeedbackRasterizationStreamSelect` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html)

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

vkCmdSetRasterizationStreamEXT is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_EXT\_extended\_dynamic\_state3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_extended_dynamic_state3.html), [VK\_EXT\_shader\_object](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_shader_object.html), [VK\_EXT\_transform\_feedback](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_transform_feedback.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html)
