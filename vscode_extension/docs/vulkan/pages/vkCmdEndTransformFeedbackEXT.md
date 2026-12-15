[**vkCmdEndTransformFeedbackEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndTransformFeedbackEXT.html) — Make transform feedback inactive in the command buffer

Transform feedback for specific transform feedback buffers is made inactive by calling:

> This functionality is superseded by [vkCmdEndTransformFeedback2EXT](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#vkCmdEndTransformFeedback2EXT). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-buffer-commands) for more information.

```c
// Provided by VK_EXT_transform_feedback
void vkCmdEndTransformFeedbackEXT(
    VkCommandBuffer                             commandBuffer,
    uint32_t                                    firstCounterBuffer,
    uint32_t                                    counterBufferCount,
    const VkBuffer*                             pCounterBuffers,
    const VkDeviceSize*                         pCounterBufferOffsets);
```

## Parameters

- `commandBuffer` is the command buffer into which the command is recorded.
- `firstCounterBuffer` is the index of the first transform feedback buffer corresponding to `pCounterBuffers`\[0] and `pCounterBufferOffsets`\[0].
- `counterBufferCount` is the size of the `pCounterBuffers` and `pCounterBufferOffsets` arrays.
- `pCounterBuffers` is `NULL` or a pointer to an array of [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html) handles to counter buffers. The counter buffers are used to record the current byte positions of each transform feedback buffer where the next vertex output data would be captured. This **can** be used by a subsequent [vkCmdBeginTransformFeedbackEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginTransformFeedbackEXT.html) call to resume transform feedback capture from this position. It can also be used by [vkCmdDrawIndirectByteCountEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawIndirectByteCountEXT.html) to determine the vertex count of the draw call.
- `pCounterBufferOffsets` is `NULL` or a pointer to an array of [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html) values specifying offsets within each of the `pCounterBuffers` where the counter values can be written. The location in each counter buffer at these offsets **must** be large enough to contain 4 bytes of data. The data stored at this location is the byte offset from the start of the transform feedback buffer binding where the next vertex data would be written. If `pCounterBufferOffsets` is `NULL`, then it is assumed the offsets are zero.

## Description

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndTransformFeedbackEXT.html#_description)

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Inside
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_GRAPHICS\_BIT
- **Command Type** State

### Conditional Rendering

vkCmdEndTransformFeedbackEXT is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_EXT\_transform\_feedback](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_transform_feedback.html), [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html)
