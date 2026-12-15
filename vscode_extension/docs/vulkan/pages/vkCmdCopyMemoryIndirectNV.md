[**vkCmdCopyMemoryIndirectNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyMemoryIndirectNV.html) — Copy data between memory regions

To copy data between two memory regions by specifying copy parameters indirectly in memory, call:

```c
// Provided by VK_NV_copy_memory_indirect
void vkCmdCopyMemoryIndirectNV(
    VkCommandBuffer commandBuffer,
    VkDeviceAddress copyBufferAddress,
    uint32_t copyCount,
    uint32_t stride);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `copyBufferAddress` is the memory address specifying the copy parameters. It is laid out as an array of [VkCopyMemoryIndirectCommandNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMemoryIndirectCommandNV.html) structures.
- `copyCount` is the number of copies to execute, and **can** be zero.
- `stride` is the stride in bytes between successive sets of copy parameters.

## Description

Each region read from `copyBufferAddress` is copied from the source region to the specified destination region.

### Valid Usage

- The [`indirectCopy`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-indirectCopy) feature **must** be enabled
- `copyBufferAddress` **must** be 4 byte aligned
- `stride` **must** be a multiple of `4` and **must** be greater than or equal to sizeof([VkCopyMemoryIndirectCommandNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMemoryIndirectCommandNV.html))
- The [VkCommandPool](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandPool.html) that `commandBuffer` was allocated from **must** support at least one of the queue types specified in [VkPhysicalDeviceCopyMemoryIndirectPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceCopyMemoryIndirectPropertiesKHR.html)::`supportedQueues`
- Each memory location accessed by this command **must** not be accessed by both a source region and a destination region, as specified in `copyBufferAddress`
- Each memory location accessed by this command **must** not be accessed by more than one destination region, as specified in `copyBufferAddress`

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

vkCmdCopyMemoryIndirectNV is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_NV\_copy\_memory\_indirect](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_copy_memory_indirect.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html)
