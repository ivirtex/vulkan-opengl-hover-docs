[**vkCmdBeginTransformFeedback2EXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginTransformFeedback2EXT.html) — Make transform feedback active in the command buffer

Transform feedback for specific transform feedback buffers is made active by calling:

> This functionality is superseded by [VK\_EXT\_transform\_feedback](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_transform_feedback.html). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-transform-feedback) for more information.

```c
// Provided by VK_KHR_device_address_commands with VK_EXT_transform_feedback
void vkCmdBeginTransformFeedback2EXT(
    VkCommandBuffer                             commandBuffer,
    uint32_t                                    firstCounterRange,
    uint32_t                                    counterRangeCount,
    const VkBindTransformFeedbackBuffer2InfoEXT* pCounterInfos);
```

## Parameters

- `commandBuffer` is the command buffer into which the command is recorded.
- `firstCounterRange` is the index of the first transform feedback buffer corresponding to `pCounterInfos`\[0].
- `counterRangeCount` is the size of the `pCounterInfos` array.
- `pCounterInfos` is `NULL` or a pointer to an array of [VkBindTransformFeedbackBuffer2InfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindTransformFeedbackBuffer2InfoEXT.html) structures defining memory ranges containing counters used to resume transform feedback from a previous location.

## Description

If `pCounterInfos` is `NULL`, it is equivalent to an array of [VkBindTransformFeedbackBuffer2InfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindTransformFeedbackBuffer2InfoEXT.html) structures with each element having a `addressRange.size` of 0.

If the `addressRange.size` of an element of `pCounterInfos` at index i is 0, transform feedback data written to `XfbBuffer` with a `XFB` `Buffer` `Number` equal to the sum of i and `firstCounterRange` will be written starting at an offset of 0 in the bound transform feedback buffer. If the `addressRange.size` of an element of `pCounterInfos` at index i is not 0, it will instead be written starting at an offset equal to the 32-bit value found at `pCounterInfos`\[i].addressRange.address.

The active transform feedback buffers will capture primitives emitted from the corresponding `XfbBuffer` in the bound graphics pipeline. Any `XfbBuffer` emitted that does not output to an active transform feedback buffer will not be captured.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginTransformFeedback2EXT.html#_description)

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

vkCmdBeginTransformFeedback2EXT is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_EXT\_transform\_feedback](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_transform_feedback.html), [VK\_KHR\_device\_address\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_device_address_commands.html), [VkBindTransformFeedbackBuffer2InfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindTransformFeedbackBuffer2InfoEXT.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html)
