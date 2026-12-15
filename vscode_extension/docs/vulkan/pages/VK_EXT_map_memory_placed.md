[**VK_EXT_map_memory_placed**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_map_memory_placed.html) — device extension

## Description

This extension allows an application to request that [vkMapMemory2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkMapMemory2KHR.html) attempt to place the memory map at a particular virtual address.

## New Structures

- Extending [VkMemoryMapInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryMapInfo.html):

  - [VkMemoryMapPlacedInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryMapPlacedInfoEXT.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceMapMemoryPlacedFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMapMemoryPlacedFeaturesEXT.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceMapMemoryPlacedPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMapMemoryPlacedPropertiesEXT.html)

## New Enum Constants

- `VK_EXT_MAP_MEMORY_PLACED_EXTENSION_NAME`
- `VK_EXT_MAP_MEMORY_PLACED_SPEC_VERSION`
- Extending [VkMemoryMapFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryMapFlagBits.html):

  - [VK\_MEMORY\_MAP\_PLACED\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryMapFlagBits.html)
- Extending [VkMemoryUnmapFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryUnmapFlagBits.html):

  - [VK\_MEMORY\_UNMAP\_RESERVE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryUnmapFlagBitsKHR.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_MEMORY\_MAP\_PLACED\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_MAP\_MEMORY\_PLACED\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_MAP\_MEMORY\_PLACED\_PROPERTIES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
