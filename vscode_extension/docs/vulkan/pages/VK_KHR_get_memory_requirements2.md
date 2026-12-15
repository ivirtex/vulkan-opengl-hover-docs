[**VK_KHR_get_memory_requirements2**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_get_memory_requirements2.html) — device extension

## Description

This extension provides new queries for memory requirements of images and buffers that can be easily extended by other extensions, without introducing any additional commands. The Vulkan 1.0 [VkMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryRequirements.html) and [VkSparseImageMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageMemoryRequirements.html) structures do not include `sType` and `pNext` members. This extension wraps them in new structures with these members, so an application can query a chain of memory requirements structures by constructing the chain and letting the implementation fill them in. A new command is added for each `vkGet*MemoryRequrements` command in core Vulkan 1.0.

## Promotion to Vulkan 1.1

All functionality in this extension is included in core Vulkan 1.1, with the KHR suffix omitted. The original type, enum, and command names are still available as aliases of the core functionality.

## New Commands

- [vkGetBufferMemoryRequirements2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetBufferMemoryRequirements2KHR.html)
- [vkGetImageMemoryRequirements2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageMemoryRequirements2KHR.html)
- [vkGetImageSparseMemoryRequirements2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageSparseMemoryRequirements2KHR.html)

## New Structures

- [VkBufferMemoryRequirementsInfo2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferMemoryRequirementsInfo2KHR.html)
- [VkImageMemoryRequirementsInfo2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageMemoryRequirementsInfo2KHR.html)
- [VkImageSparseMemoryRequirementsInfo2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSparseMemoryRequirementsInfo2KHR.html)
- [VkMemoryRequirements2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryRequirements2KHR.html)
- [VkSparseImageMemoryRequirements2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageMemoryRequirements2KHR.html)

## New Enum Constants

- `VK_KHR_GET_MEMORY_REQUIREMENTS_2_EXTENSION_NAME`
- `VK_KHR_GET_MEMORY_REQUIREMENTS_2_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_BUFFER\_MEMORY\_REQUIREMENTS\_INFO\_2\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMAGE\_MEMORY\_REQUIREMENTS\_INFO\_2\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMAGE\_SPARSE\_MEMORY\_REQUIREMENTS\_INFO\_2\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_MEMORY\_REQUIREMENTS\_2\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SPARSE\_IMAGE\_MEMORY\_REQUIREMENTS\_2\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
