[**VK_KHR_external_fence_fd**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_external_fence_fd.html) — device extension

## Description

An application using external memory may wish to synchronize access to that memory using fences. This extension enables an application to export fence payload to and import fence payload from POSIX file descriptors.

## New Commands

- [vkGetFenceFdKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetFenceFdKHR.html)
- [vkImportFenceFdKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkImportFenceFdKHR.html)

## New Structures

- [VkFenceGetFdInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFenceGetFdInfoKHR.html)
- [VkImportFenceFdInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportFenceFdInfoKHR.html)

## New Enum Constants

- `VK_KHR_EXTERNAL_FENCE_FD_EXTENSION_NAME`
- `VK_KHR_EXTERNAL_FENCE_FD_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_FENCE\_GET\_FD\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMPORT\_FENCE\_FD\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
