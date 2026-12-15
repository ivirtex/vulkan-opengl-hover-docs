[**vkCmdCopyMemoryIndirectKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyMemoryIndirectKHR.html) — Copy data between memory regions

To copy data between two memory regions by specifying copy parameters indirectly in memory, call:

```c
// Provided by VK_KHR_copy_memory_indirect
void vkCmdCopyMemoryIndirectKHR(
    VkCommandBuffer commandBuffer,
    const VkCopyMemoryIndirectInfoKHR* pCopyMemoryIndirectInfo);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `pCopyMemoryIndirectInfo` is a pointer to a [VkCopyMemoryIndirectInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMemoryIndirectInfoKHR.html) structure containing the copy parameters, including the number of copies to execute and a strided array of [VkCopyMemoryIndirectCommandKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMemoryIndirectCommandKHR.html) structures.

## Description

Each region specified in the memory referenced by `pCopyMemoryIndirectInfo->copyAddressRange` is copied from the source region to the specified destination region.

### Valid Usage

- The [`indirectMemoryCopy`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-indirectMemoryCopy) feature **must** be enabled
- The [VkCommandPool](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandPool.html) that `commandBuffer` was allocated from **must** support at least one of the queue types specified in [VkPhysicalDeviceCopyMemoryIndirectPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceCopyMemoryIndirectPropertiesKHR.html)::`supportedQueues`
- `commandBuffer` must not be a protected command buffer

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

vkCmdCopyMemoryIndirectKHR is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_KHR\_copy\_memory\_indirect](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_copy_memory_indirect.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkCopyMemoryIndirectInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMemoryIndirectInfoKHR.html)
