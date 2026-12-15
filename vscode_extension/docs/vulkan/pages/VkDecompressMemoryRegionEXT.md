[**VkDecompressMemoryRegionEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDecompressMemoryRegionEXT.html) — Structure specifying decompression region

The `VkDecompressMemoryRegionEXT` structure is defined as:

```c
// Provided by VK_EXT_memory_decompression
typedef struct VkDecompressMemoryRegionEXT {
    VkDeviceAddress srcAddress;
    VkDeviceAddress dstAddress;
    VkDeviceSize compressedSize;
    VkDeviceSize decompressedSize;
} VkDecompressMemoryRegionEXT;
```

## Members

- `srcAddress` is the address where compressed data is stored.
- `dstAddress` is the destination address where decompressed data will be written.
- `compressedSize` is the size of compressed data in bytes.
- `decompressedSize` is the size of decompressed data in bytes.

## Description

Accesses to compressed and decompressed data specified in `srcAddress` and `dstAddress` **must** be [synchronized](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies) with the [VK\_PIPELINE\_STAGE\_2\_MEMORY\_DECOMPRESSION\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) [pipeline stage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-pipeline-stages) with [access type](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-access-types) of [VK\_ACCESS\_2\_MEMORY\_DECOMPRESSION\_READ\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) or [VK\_ACCESS\_2\_MEMORY\_DECOMPRESSION\_WRITE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html).

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkDecompressMemoryRegionEXT.html#_description)

## See Also

[VK\_EXT\_memory\_decompression](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_memory_decompression.html), [VkDecompressMemoryInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDecompressMemoryInfoEXT.html), [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html)
