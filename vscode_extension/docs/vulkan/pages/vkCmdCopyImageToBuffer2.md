[**vkCmdCopyImageToBuffer2**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyImageToBuffer2.html) — Copy image data into a buffer

To copy data from an image object to a buffer object, call:

```c
// Provided by VK_VERSION_1_3
void vkCmdCopyImageToBuffer2(
    VkCommandBuffer commandBuffer,
    const VkCopyImageToBufferInfo2* pCopyImageToBufferInfo);
```

```c
// Provided by VK_KHR_copy_commands2
// Equivalent to vkCmdCopyImageToBuffer2
void vkCmdCopyImageToBuffer2KHR(
    VkCommandBuffer commandBuffer,
    const VkCopyImageToBufferInfo2* pCopyImageToBufferInfo);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `pCopyImageToBufferInfo` is a pointer to a [VkCopyImageToBufferInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyImageToBufferInfo2.html) structure describing the copy parameters.

## Description

This command is functionally identical to [vkCmdCopyImageToBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyImageToBuffer.html), but includes extensible sub-structures that include `sType` and `pNext` parameters, allowing them to be more easily extended.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyImageToBuffer2.html#_description)

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Outside
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT, VK\_QUEUE\_GRAPHICS\_BIT, VK\_QUEUE\_TRANSFER\_BIT
- **Command Type** Action

### Conditional Rendering

vkCmdCopyImageToBuffer2 is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_KHR\_copy\_commands2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_copy_commands2.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkCopyImageToBufferInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyImageToBufferInfo2.html)
