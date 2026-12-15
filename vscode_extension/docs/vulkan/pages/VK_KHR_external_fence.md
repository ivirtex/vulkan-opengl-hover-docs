[**VK_KHR_external_fence**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_external_fence.html) — device extension

## Description

An application using external memory may wish to synchronize access to that memory using fences. This extension enables an application to create fences from which non-Vulkan handles that reference the underlying synchronization primitive can be exported.

## Promotion to Vulkan 1.1

All functionality in this extension is included in core Vulkan 1.1, with the KHR suffix omitted. The original type, enum, and command names are still available as aliases of the core functionality.

## New Structures

- Extending [VkFenceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkFenceCreateInfo.html):

  - [VkExportFenceCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportFenceCreateInfoKHR.html)

## New Enums

- [VkFenceImportFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFenceImportFlagBitsKHR.html)

## New Bitmasks

- [VkFenceImportFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFenceImportFlagsKHR.html)

## New Enum Constants

- `VK_KHR_EXTERNAL_FENCE_EXTENSION_NAME`
- `VK_KHR_EXTERNAL_FENCE_SPEC_VERSION`
- Extending [VkFenceImportFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkFenceImportFlagBits.html):

  - [VK\_FENCE\_IMPORT\_TEMPORARY\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFenceImportFlagBitsKHR.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_EXPORT\_FENCE\_CREATE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
