[**VK_NV_memory_decompression**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_memory_decompression.html) — device extension

## Description

This extension adds support for performing memory to memory decompression.

## New Commands

- [vkCmdDecompressMemoryIndirectCountNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDecompressMemoryIndirectCountNV.html)
- [vkCmdDecompressMemoryNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDecompressMemoryNV.html)

## New Structures

- [VkDecompressMemoryRegionNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDecompressMemoryRegionNV.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceMemoryDecompressionFeaturesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMemoryDecompressionFeaturesNV.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceMemoryDecompressionPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMemoryDecompressionPropertiesNV.html)

## New Enums

- [VkMemoryDecompressionMethodFlagBitsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryDecompressionMethodFlagBitsNV.html)

## New Bitmasks

- [VkMemoryDecompressionMethodFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryDecompressionMethodFlagsNV.html)

## New Enum Constants

- `VK_NV_MEMORY_DECOMPRESSION_EXTENSION_NAME`
- `VK_NV_MEMORY_DECOMPRESSION_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_MEMORY\_DECOMPRESSION\_FEATURES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_MEMORY\_DECOMPRESSION\_PROPERTIES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
