[**VK_EXT_external_memory_metal**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_external_memory_metal.html) — device extension

## Description

An application may wish to reference device memory in multiple Vulkan device instances, in multiple processes, and/or in Metal API. This extension enables an application to export and import Metal handles from Vulkan memory objects such that the underlying resources can be referenced outside the scope of the Vulkan device instance that created them.

## New Commands

- [vkGetMemoryMetalHandleEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetMemoryMetalHandleEXT.html)
- [vkGetMemoryMetalHandlePropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetMemoryMetalHandlePropertiesEXT.html)

## New Structures

- [VkMemoryGetMetalHandleInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryGetMetalHandleInfoEXT.html)
- [VkMemoryMetalHandlePropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryMetalHandlePropertiesEXT.html)
- Extending [VkMemoryAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateInfo.html):

  - [VkImportMemoryMetalHandleInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportMemoryMetalHandleInfoEXT.html)

## New Enum Constants

- `VK_EXT_EXTERNAL_MEMORY_METAL_EXTENSION_NAME`
- `VK_EXT_EXTERNAL_MEMORY_METAL_SPEC_VERSION`
- Extending [VkExternalMemoryHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBits.html):

  - [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_MTLBUFFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsKHR.html)
  - [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_MTLHEAP\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsKHR.html)
  - [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_MTLTEXTURE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsKHR.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_IMPORT\_MEMORY\_METAL\_HANDLE\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_MEMORY\_GET\_METAL\_HANDLE\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_MEMORY\_METAL\_HANDLE\_PROPERTIES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
