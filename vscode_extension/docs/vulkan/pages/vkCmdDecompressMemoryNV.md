[**vkCmdDecompressMemoryNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDecompressMemoryNV.html) — Decompress memory containing compressed data

To decompress memory containing compressed data, call:

```c
// Provided by VK_NV_memory_decompression
void vkCmdDecompressMemoryNV(
    VkCommandBuffer commandBuffer,
    uint32_t decompressRegionCount,
    const VkDecompressMemoryRegionNV* pDecompressMemoryRegions);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `decompressRegionCount` is the number of memory regions to decompress.
- `pDecompressMemoryRegions` is a pointer to an array of `decompressRegionCount` [VkDecompressMemoryRegionNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDecompressMemoryRegionNV.html) structures specifying decompression parameters.

## Description

Each region specified in `pDecompressMemoryRegions` is decompressed from the compressed to decompressed region based on the decompression method specified in [VkDecompressMemoryRegionNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDecompressMemoryRegionNV.html)::`decompressionMethod`. If the regions containing compressed and decompressed data overlap, the decompression behavior is undefined.

### Valid Usage

- The [`memoryDecompression`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-memoryDecompression) feature **must** be enabled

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

vkCmdDecompressMemoryNV is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_NV\_memory\_decompression](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_memory_decompression.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkDecompressMemoryRegionNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDecompressMemoryRegionNV.html)
