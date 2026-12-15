[**VK_KHR_external_fence_win32**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_external_fence_win32.html) — device extension

## Description

An application using external memory may wish to synchronize access to that memory using fences. This extension enables an application to export fence payload to and import fence payload from Windows handles.

## New Commands

- [vkGetFenceWin32HandleKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetFenceWin32HandleKHR.html)
- [vkImportFenceWin32HandleKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkImportFenceWin32HandleKHR.html)

## New Structures

- [VkFenceGetWin32HandleInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFenceGetWin32HandleInfoKHR.html)
- [VkImportFenceWin32HandleInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportFenceWin32HandleInfoKHR.html)
- Extending [VkFenceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkFenceCreateInfo.html):

  - [VkExportFenceWin32HandleInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportFenceWin32HandleInfoKHR.html)

## New Enum Constants

- `VK_KHR_EXTERNAL_FENCE_WIN32_EXTENSION_NAME`
- `VK_KHR_EXTERNAL_FENCE_WIN32_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_EXPORT\_FENCE\_WIN32\_HANDLE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_FENCE\_GET\_WIN32\_HANDLE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMPORT\_FENCE\_WIN32\_HANDLE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
