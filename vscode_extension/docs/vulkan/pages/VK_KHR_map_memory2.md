[**VK_KHR_map_memory2**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_map_memory2.html) — device extension

## Description

This extension provides extensible versions of the Vulkan memory map and unmap commands. The new commands are functionally identical to the core commands, except that their parameters are specified using extensible structures that can be used to pass extension-specific information.

## New Commands

- [vkMapMemory2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkMapMemory2KHR.html)
- [vkUnmapMemory2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkUnmapMemory2KHR.html)

## New Structures

- [VkMemoryMapInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryMapInfoKHR.html)
- [VkMemoryUnmapInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryUnmapInfoKHR.html)

## New Enums

- [VkMemoryUnmapFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryUnmapFlagBitsKHR.html)

## New Bitmasks

- [VkMemoryUnmapFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryUnmapFlagsKHR.html)

## New Enum Constants

- `VK_KHR_MAP_MEMORY_2_EXTENSION_NAME`
- `VK_KHR_MAP_MEMORY_2_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_MEMORY\_MAP\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_MEMORY\_UNMAP\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## Promotion to Vulkan 1.4

Functionality in this extension is included in core Vulkan 1.4 with the KHR suffix omitted. The original type, enum, and command names are still available as aliases of the core functionality.
