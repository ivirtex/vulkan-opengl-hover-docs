[**vkCmdSetDiscardRectangleEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDiscardRectangleEXT.html) — Set discard rectangles dynamically for a command buffer

To [dynamically set](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-dynamic-state) the discard rectangles, call:

```c
// Provided by VK_EXT_discard_rectangles
void vkCmdSetDiscardRectangleEXT(
    VkCommandBuffer commandBuffer,
    uint32_t firstDiscardRectangle,
    uint32_t discardRectangleCount,
    const VkRect2D* pDiscardRectangles);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `firstDiscardRectangle` is the index of the first discard rectangle whose state is updated by the command.
- `discardRectangleCount` is the number of discard rectangles whose state is updated by the command.
- `pDiscardRectangles` is a pointer to an array of [VkRect2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkRect2D.html) structures specifying discard rectangles.

## Description

The discard rectangle taken from element i of `pDiscardRectangles` replaces the current state for the discard rectangle at index `firstDiscardRectangle` + i, for i in [0, `discardRectangleCount`).

This command sets the discard rectangles for subsequent drawing commands when drawing using [shader objects](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-objects), or when the graphics pipeline is created with [VK\_DYNAMIC\_STATE\_DISCARD\_RECTANGLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) set in [VkPipelineDynamicStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDynamicStateCreateInfo.html)::`pDynamicStates`. Otherwise, this state is specified by the [VkPipelineDiscardRectangleStateCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDiscardRectangleStateCreateInfoEXT.html)::`pDiscardRectangles` values used to create the currently active pipeline.

### Valid Usage

- The sum of `firstDiscardRectangle` and `discardRectangleCount` **must** be less than or equal to [VkPhysicalDeviceDiscardRectanglePropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDiscardRectanglePropertiesEXT.html)::`maxDiscardRectangles`
- The `x` and `y` members of `offset` in each [VkRect2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkRect2D.html) element of `pDiscardRectangles` **must** be greater than or equal to `0`
- Evaluation of (`offset.x` + `extent.width`) in each [VkRect2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkRect2D.html) element of `pDiscardRectangles` **must** not cause a signed integer addition overflow
- Evaluation of (`offset.y` + `extent.height`) in each [VkRect2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkRect2D.html) element of `pDiscardRectangles` **must** not cause a signed integer addition overflow
- If this command is recorded in a secondary command buffer with [VkCommandBufferInheritanceViewportScissorInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferInheritanceViewportScissorInfoNV.html)::`viewportScissor2D` enabled, then this function **must** not be called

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

vkCmdSetDiscardRectangleEXT is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_EXT\_discard\_rectangles](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_discard_rectangles.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkRect2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkRect2D.html)
