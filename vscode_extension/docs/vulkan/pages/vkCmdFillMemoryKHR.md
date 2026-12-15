[**vkCmdFillMemoryKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdFillMemoryKHR.html) — Fill a memory range with a fixed 4-byte bit pattern

To fill a memory range with a fixed 4-byte bit pattern, call:

```c
// Provided by VK_KHR_device_address_commands
void vkCmdFillMemoryKHR(
    VkCommandBuffer commandBuffer,
    const VkDeviceAddressRangeKHR* pDstRange,
    VkAddressCommandFlagsKHR dstFlags,
    uint32_t data);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `pDstRange` is a pointer to the [VkDeviceAddressRangeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddressRangeKHR.html) selecting the memory range to be filled.
- `dstFlags` is a [VkAddressCommandFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAddressCommandFlagsKHR.html) value defining the copy flags for the destination address range.
- `data` is the 4-byte word written repeatedly to the destination range to fill `pDstRange->size` bytes of data.

## Description

> The bit pattern of `data` is determined by the host endianness. For example, an unsigned integer value of `1` will result in a different bit pattern on a little endian machine compared to a big endian machine.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdFillMemoryKHR.html#_description)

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

vkCmdFillMemoryKHR is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_KHR\_device\_address\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_device_address_commands.html), [VkAddressCommandFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAddressCommandFlagsKHR.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkDeviceAddressRangeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddressRangeKHR.html)
