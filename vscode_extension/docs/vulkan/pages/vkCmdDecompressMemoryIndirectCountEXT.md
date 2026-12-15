[**vkCmdDecompressMemoryIndirectCountEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDecompressMemoryIndirectCountEXT.html) — Indirect decompress data between memory regions

To decompress data between one or more memory regions by specifying decompression parameters indirectly in a buffer, call:

```c
// Provided by VK_EXT_memory_decompression
void vkCmdDecompressMemoryIndirectCountEXT(
    VkCommandBuffer commandBuffer,
    VkMemoryDecompressionMethodFlagsEXT decompressionMethod,
    VkDeviceAddress indirectCommandsAddress,
    VkDeviceAddress indirectCommandsCountAddress,
    uint32_t maxDecompressionCount,
    uint32_t stride);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `decompressionMethod` is a bitmask of [VkMemoryDecompressionMethodFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryDecompressionMethodFlagBitsEXT.html) with a single bit set specifying the method used to decompress data.
- `indirectCommandsAddress` is the device address containing decompression parameters laid out as an array of [VkDecompressMemoryRegionEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDecompressMemoryRegionEXT.html) structures.
- `indirectCommandsCountAddress` is the device address containing a 32-bit integer value specifying the decompression count.
- `maxDecompressionCount` is the maximum number of decompressions that will be executed. The actual number of executed decompressions is the minimum of the count specified in `indirectCommandsCountAddress` and `maxDecompressionCount`.
- `stride` is the byte stride between successive sets of decompression parameters located starting from `indirectCommandsAddress`.

## Description

Each region specified in `indirectCommandsAddress` is decompressed from the source to destination region based on the specified `decompressionMethod`.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDecompressMemoryIndirectCountEXT.html#_description)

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

vkCmdDecompressMemoryIndirectCountEXT is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_EXT\_memory\_decompression](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_memory_decompression.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html), [VkMemoryDecompressionMethodFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryDecompressionMethodFlagsEXT.html)
