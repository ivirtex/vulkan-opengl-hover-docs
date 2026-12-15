[**VK_FUCHSIA_external_memory**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FUCHSIA_external_memory.html) — device extension

## Description

Vulkan apps may wish to export or import device memory handles to or from other logical devices, instances, or APIs.

This memory sharing can eliminate copies of memory buffers when different subsystems need to interoperate on them. Sharing memory buffers may also facilitate a better distribution of processing workload for more complex memory manipulation pipelines.

## New Commands

- [vkGetMemoryZirconHandleFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetMemoryZirconHandleFUCHSIA.html)
- [vkGetMemoryZirconHandlePropertiesFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetMemoryZirconHandlePropertiesFUCHSIA.html)

## New Structures

- [VkMemoryGetZirconHandleInfoFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryGetZirconHandleInfoFUCHSIA.html)
- [VkMemoryZirconHandlePropertiesFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryZirconHandlePropertiesFUCHSIA.html)
- Extending [VkMemoryAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateInfo.html):

  - [VkImportMemoryZirconHandleInfoFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportMemoryZirconHandleInfoFUCHSIA.html)

## New Enum Constants

- `VK_FUCHSIA_EXTERNAL_MEMORY_EXTENSION_NAME`
- `VK_FUCHSIA_EXTERNAL_MEMORY_SPEC_VERSION`
- Extending [VkExternalMemoryHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBits.html):

  - [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_ZIRCON\_VMO\_BIT\_FUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsKHR.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_IMPORT\_MEMORY\_ZIRCON\_HANDLE\_INFO\_FUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_MEMORY\_GET\_ZIRCON\_HANDLE\_INFO\_FUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_MEMORY\_ZIRCON\_HANDLE\_PROPERTIES\_FUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
