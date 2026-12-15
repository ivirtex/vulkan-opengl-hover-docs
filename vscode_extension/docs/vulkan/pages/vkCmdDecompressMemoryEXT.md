[**vkCmdDecompressMemoryEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDecompressMemoryEXT.html) — Decompress data between memory regions

To decompress memory containing compressed data, call:

```c
// Provided by VK_EXT_memory_decompression
void vkCmdDecompressMemoryEXT(
    VkCommandBuffer commandBuffer,
    const VkDecompressMemoryInfoEXT* pDecompressMemoryInfoEXT);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `pDecompressMemoryInfoEXT` is a pointer to a [VkDecompressMemoryInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDecompressMemoryInfoEXT.html) structure describing the decompression parameters.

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

vkCmdDecompressMemoryEXT is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_EXT\_memory\_decompression](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_memory_decompression.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkDecompressMemoryInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDecompressMemoryInfoEXT.html)
