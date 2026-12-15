[**vkCmdCopyBuffer**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyBuffer.html) — Copy data between buffer regions

To copy data between buffer objects, call:

```c
// Provided by VK_VERSION_1_0
void vkCmdCopyBuffer(
    VkCommandBuffer commandBuffer,
    VkBuffer srcBuffer,
    VkBuffer dstBuffer,
    uint32_t regionCount,
    const VkBufferCopy* pRegions);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `srcBuffer` is the source buffer.
- `dstBuffer` is the destination buffer.
- `regionCount` is the number of regions to copy.
- `pRegions` is a pointer to an array of [VkBufferCopy](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCopy.html) structures specifying the regions to copy.

## Description

Each source region specified by `pRegions` is copied from the source buffer to the destination region of the destination buffer.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyBuffer.html#_description)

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

vkCmdCopyBuffer is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html), [VkBufferCopy](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCopy.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html)
