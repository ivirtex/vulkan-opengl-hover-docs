[**vkCmdBeginPerTileExecutionQCOM**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginPerTileExecutionQCOM.html) — Begin per-tile execution mode

To enable the per-tile execution model, call:

```c
// Provided by VK_QCOM_tile_shading
void vkCmdBeginPerTileExecutionQCOM(
    VkCommandBuffer commandBuffer,
    const VkPerTileBeginInfoQCOM* pPerTileBeginInfo);
```

## Parameters

- `commandBuffer` is the command buffer in which to record the command.
- `pPerTileBeginInfo` is a pointer to a [VkPerTileBeginInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerTileBeginInfoQCOM.html) structure containing information about how the *per-tile execution model* is started.

## Description

When *per-tile execution model* is enabled, recorded `vkCmdDraw*` or `vkCmdDispatch*` commands are invoked per tile. That is, the recorded draw or dispatch is invoked exactly once for each *covered tile*. The set of *covered tiles* for a given render pass instance consists of the set of render pass tiles, which **can** be queried with `VK_QCOM_tile_properties`, that are completely or partially covered by the `renderArea` for the render pass instance. The draw or dispatch commands **may** be invoked for uncovered tiles.

Each per-tile command invocation is associated with a single tile, the *active tile*. These per-tile invocations are not specified to execute in any particular order, but the size and offset of the *active tile* is available via shader built-ins.

When *per-tile execution model* is enabled, the following restrictions apply:

- Transform feedback commands such as [vkCmdBeginTransformFeedbackEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginTransformFeedbackEXT.html), [vkCmdEndTransformFeedbackEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndTransformFeedbackEXT.html), [vkCmdBeginQueryIndexedEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginQueryIndexedEXT.html), and [vkCmdEndQueryIndexedEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndQueryIndexedEXT.html), **must** not be recorded.
- Query commands such as [vkCmdWriteTimestamp](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteTimestamp.html), [vkCmdDebugMarkerBeginEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDebugMarkerBeginEXT.html), [vkCmdDebugMarkerEndEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDebugMarkerEndEXT.html), [vkCmdDebugMarkerInsertEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDebugMarkerInsertEXT.html), [vkCmdBeginQuery](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginQuery.html), and [vkCmdEndQuery](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndQuery.html), **must** not be recorded.
- Event commands such as [vkCmdWaitEvents2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWaitEvents2.html) and [vkCmdWaitEvents](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWaitEvents.html) **must** not be recorded.
- Render pass clears like [vkCmdClearAttachments](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdClearAttachments.html) **must** not be recorded.
- Access of an attachment with layout [VK\_IMAGE\_LAYOUT\_ATTACHMENT\_FEEDBACK\_LOOP\_OPTIMAL\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html) as provided by `VK_EXT_attachment_feedback_loop_layout` is disallowed.
- Any commands that would cause invocations of one of the following shader stages are not allowed

  - tessellation
  - geometry
  - ray tracing
  - mesh shading

### Valid Usage

- The current render pass **must** be a [tile shading render pass](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-tile-shading)
- The [tileShadingPerTileDispatch](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-tileShadingPerTileDispatch) or [tileShadingPerTileDraw](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-tileShadingPerTileDraw) feature must be enabled

### Host Synchronization

- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Inside
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT, VK\_QUEUE\_GRAPHICS\_BIT
- **Command Type** State

### Conditional Rendering

vkCmdBeginPerTileExecutionQCOM is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_QCOM\_tile\_shading](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_tile_shading.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkPerTileBeginInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerTileBeginInfoQCOM.html)
