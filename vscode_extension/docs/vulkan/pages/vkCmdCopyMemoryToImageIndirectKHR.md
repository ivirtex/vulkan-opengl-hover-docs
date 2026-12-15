[**vkCmdCopyMemoryToImageIndirectKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyMemoryToImageIndirectKHR.html) — Copy data from a memory region to an image object

To copy data from a memory region to an image object by specifying copy parameters in memory, call:

```c
// Provided by VK_KHR_copy_memory_indirect
void vkCmdCopyMemoryToImageIndirectKHR(
    VkCommandBuffer commandBuffer,
    const VkCopyMemoryToImageIndirectInfoKHR* pCopyMemoryToImageIndirectInfo);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `pCopyMemoryToImageIndirectInfo` is a pointer to a [VkCopyMemoryToImageIndirectInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMemoryToImageIndirectInfoKHR.html) structure which contains the copy parameters, including the number of copies to execute and a strided array of [VkCopyMemoryToImageIndirectCommandKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMemoryToImageIndirectCommandKHR.html) structures.

## Description

Each region specified in the memory referenced by `pCopyMemoryToImageIndirectInfo->copyAddressRange` is copied from the source region to an image region in the destination image. If the destination image is of type [VK\_IMAGE\_TYPE\_3D](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageType.html), the starting slice and number of slices to copy are specified in `pImageSubresources->baseArrayLayer` and `pImageSubresources->layerCount` respectively as `imageOffset` and `imageExtent` from [VkCopyMemoryToImageIndirectCommandKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMemoryToImageIndirectCommandKHR.html) are only available at device execution time.

### Valid Usage

- The [`indirectMemoryToImageCopy`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-indirectMemoryToImageCopy) feature **must** be enabled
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

vkCmdCopyMemoryToImageIndirectKHR is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_KHR\_copy\_memory\_indirect](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_copy_memory_indirect.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkCopyMemoryToImageIndirectInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMemoryToImageIndirectInfoKHR.html)
