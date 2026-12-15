[**vkCmdUpdateMemoryKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdUpdateMemoryKHR.html) — Update the content of device memory from host memory

To update device memory inline in a command buffer, call:

```c
// Provided by VK_KHR_device_address_commands
void vkCmdUpdateMemoryKHR(
    VkCommandBuffer commandBuffer,
    const VkDeviceAddressRangeKHR* pDstRange,
    VkAddressCommandFlagsKHR dstFlags,
    VkDeviceSize dataSize,
    const void* pData);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `pDstRange` is a pointer to the [VkDeviceAddressRangeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddressRangeKHR.html) selecting the memory range to be updated.
- `dstFlags` is a [VkAddressCommandFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAddressCommandFlagsKHR.html) value defining the copy flags for the destination address range.
- `dataSize` is the number of bytes to update, and **must** be a multiple of 4.
- `pData` is a pointer to the source data for the buffer update, and **must** be at least `dataSize` bytes in size.

## Description

The source data is copied from `pData` to the command buffer when the command is called, and then copied to `dstRange` when the command is executed on a device.

> Due to the data being copied into command buffers, [memory range copies](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#copies-memory-ranges) are recommended for larger data transfers, to avoid excessive memory consumption.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdUpdateMemoryKHR.html#_description)

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Outside
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_TRANSFER\_BIT
- **Command Type** Action

### Conditional Rendering

vkCmdUpdateMemoryKHR is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_KHR\_device\_address\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_device_address_commands.html), [VkAddressCommandFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAddressCommandFlagsKHR.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkDeviceAddressRangeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddressRangeKHR.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html)
