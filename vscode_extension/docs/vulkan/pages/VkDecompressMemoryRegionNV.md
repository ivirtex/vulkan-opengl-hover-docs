[**VkDecompressMemoryRegionNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDecompressMemoryRegionNV.html) — Structure specifying decompression region parameters

The `VkDecompressMemoryRegionNV` structure is defined as:

```c
// Provided by VK_NV_memory_decompression
typedef struct VkDecompressMemoryRegionNV {
    VkDeviceAddress srcAddress;
    VkDeviceAddress dstAddress;
    VkDeviceSize compressedSize;
    VkDeviceSize decompressedSize;
    VkMemoryDecompressionMethodFlagsEXT decompressionMethod;
} VkDecompressMemoryRegionNV;
```

## Members

- `srcAddress` is the address where compressed data is stored.
- `dstAddress` is the destination address where decompressed data will be written.
- `compressedSize` is the size of compressed data in bytes.
- `decompressedSize` is the size of decompressed data in bytes.
- `decompressionMethod` is a bitmask of [VkMemoryDecompressionMethodFlagBitsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryDecompressionMethodFlagBitsNV.html) with a single bit set specifying the method used to decompress data.

## Description

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkDecompressMemoryRegionNV.html#_description)

## See Also

[VK\_NV\_memory\_decompression](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_memory_decompression.html), [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkMemoryDecompressionMethodFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryDecompressionMethodFlagsEXT.html), [vkCmdDecompressMemoryNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDecompressMemoryNV.html)
