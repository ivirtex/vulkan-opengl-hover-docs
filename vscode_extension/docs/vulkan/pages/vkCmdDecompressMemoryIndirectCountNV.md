[**vkCmdDecompressMemoryIndirectCountNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDecompressMemoryIndirectCountNV.html) — Indirect decompress data between memory regions

To decompress data between one or more memory regions by specifying decompression parameters indirectly in a buffer, call:

```c
// Provided by VK_NV_memory_decompression
void vkCmdDecompressMemoryIndirectCountNV(
    VkCommandBuffer commandBuffer,
    VkDeviceAddress indirectCommandsAddress,
    VkDeviceAddress indirectCommandsCountAddress,
    uint32_t stride);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `indirectCommandsAddress` is the device address containing decompression parameters laid out as an array of [VkDecompressMemoryRegionNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDecompressMemoryRegionNV.html) structures.
- `indirectCommandsCountAddress` is the device address containing a 32-bit integer value specifying the decompression count.
- `stride` is the byte stride between successive sets of decompression parameters located starting from `indirectCommandsAddress`.

## Description

Each region specified in `indirectCommandsAddress` is decompressed from the source to destination region based on the specified `decompressionMethod`.

### Valid Usage

- The [`memoryDecompression`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-memoryDecompression) feature **must** be enabled
- `indirectCommandsAddress` **must** be a device address allocated to the application from a buffer created with the [VK\_BUFFER\_USAGE\_INDIRECT\_BUFFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html) usage flag set
- `indirectCommandsAddress` **must** be a multiple of `4`
- `indirectCommandsCountAddress` **must** be a device address allocated to the application from a buffer created with the [VK\_BUFFER\_USAGE\_INDIRECT\_BUFFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html) usage flag set
- `indirectCommandsCountAddress` **must** be a multiple of `4`
- The count stored in `indirectCommandsCountAddress` **must** be less than or equal to `VkPhysicalDeviceMemoryDecompressionPropertiesEXT`::`maxDecompressionIndirectCount`
- All device addresses between `indirectCommandsAddress` and `indirectCommandsAddress` + (`stride` × (count stored in `indirectCommandsCountAddress`)) - 1 **must** be in the buffer device address range of the same buffer
- `stride` **must** be a multiple of `4` and **must** be greater than or equal to sizeof([VkDecompressMemoryRegionNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDecompressMemoryRegionNV.html))

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Outside
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT, VK\_QUEUE\_GRAPHICS\_BIT
- **Command Type** Action

### Conditional Rendering

vkCmdDecompressMemoryIndirectCountNV is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_NV\_memory\_decompression](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_memory_decompression.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html)
