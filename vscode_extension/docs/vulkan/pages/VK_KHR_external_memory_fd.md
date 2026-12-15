[**VK_KHR_external_memory_fd**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_external_memory_fd.html) — device extension

## Description

An application may wish to reference device memory in multiple Vulkan logical devices or instances, in multiple processes, and/or in multiple APIs. This extension enables an application to export POSIX file descriptor handles from Vulkan memory objects and to import Vulkan memory objects from POSIX file descriptor handles exported from other Vulkan memory objects or from similar resources in other APIs.

## New Commands

- [vkGetMemoryFdKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetMemoryFdKHR.html)
- [vkGetMemoryFdPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetMemoryFdPropertiesKHR.html)

## New Structures

- [VkMemoryFdPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryFdPropertiesKHR.html)
- [VkMemoryGetFdInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryGetFdInfoKHR.html)
- Extending [VkMemoryAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateInfo.html):

  - [VkImportMemoryFdInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportMemoryFdInfoKHR.html)

## New Enum Constants

- `VK_KHR_EXTERNAL_MEMORY_FD_EXTENSION_NAME`
- `VK_KHR_EXTERNAL_MEMORY_FD_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_IMPORT\_MEMORY\_FD\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_MEMORY\_FD\_PROPERTIES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_MEMORY\_GET\_FD\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
