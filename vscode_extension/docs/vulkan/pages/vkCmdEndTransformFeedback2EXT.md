[**vkCmdEndTransformFeedback2EXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndTransformFeedback2EXT.html) — Make transform feedback inactive in the command buffer

Transform feedback for specific transform feedback buffers is made inactive by calling:

> This functionality is superseded by [VK\_EXT\_transform\_feedback](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_transform_feedback.html). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-transform-feedback) for more information.

```c
// Provided by VK_KHR_device_address_commands with VK_EXT_transform_feedback
void vkCmdEndTransformFeedback2EXT(
    VkCommandBuffer                             commandBuffer,
    uint32_t                                    firstCounterRange,
    uint32_t                                    counterRangeCount,
    const VkBindTransformFeedbackBuffer2InfoEXT* pCounterInfos);
```

## Parameters

- `commandBuffer` is the command buffer into which the command is recorded.
- `firstCounterRange` is the index of the first transform feedback buffer corresponding to `pCounterInfos`\[0].
- `counterRangeCount` is the size of the `pCounterInfos` array.
- `pCounterInfos` is `NULL` or a pointer to an array of [VkBindTransformFeedbackBuffer2InfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindTransformFeedbackBuffer2InfoEXT.html) structures defining memory ranges used to write counters used to later resume transform feedback.

## Description

If `pCounterInfos` is `NULL`, it is equivalent to an array of [VkBindTransformFeedbackBuffer2InfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindTransformFeedbackBuffer2InfoEXT.html) structures with each element having a `addressRange.size` of 0.

If the `addressRange.size` of an element of `pCounterInfos` at index i is 0, no data is written to the address range. If the `addressRange.size` of an element of `pCounterInfos` at index i is not 0, the byte offset, where the next vertex data would be written to in the transform feedback buffer at a binding equal to the sum of i and `firstCounterRange`, is written to that range’s `address`.

### Valid Usage

- `VkPhysicalDeviceTransformFeedbackFeaturesEXT`::`transformFeedback` **must** be enabled
- Transform feedback **must** be active
- `firstCounterBuffer` **must** be less than `VkPhysicalDeviceTransformFeedbackPropertiesEXT`::`maxTransformFeedbackBuffers`
- The sum of `firstCounterBuffer` and `counterRangeCount` **must** be less than or equal to `VkPhysicalDeviceTransformFeedbackPropertiesEXT`::`maxTransformFeedbackBuffers`
- This command **must** not be recorded when [per-tile execution model](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-per-tile-execution-model) is enabled

<!--THE END-->

- Each element of `pCounterInfos` **must** have a `addressRange.size` that is either 0 or greater than or equal to 4
- For each element of `pCounterInfos` with a non-zero address, the buffer the address was queried from **must** have been created with the [VK\_BUFFER\_USAGE\_TRANSFORM\_FEEDBACK\_COUNTER\_BUFFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html) usage flag set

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

vkCmdEndTransformFeedback2EXT is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_EXT\_transform\_feedback](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_transform_feedback.html), [VK\_KHR\_device\_address\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_device_address_commands.html), [VkBindTransformFeedbackBuffer2InfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindTransformFeedbackBuffer2InfoEXT.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html)
