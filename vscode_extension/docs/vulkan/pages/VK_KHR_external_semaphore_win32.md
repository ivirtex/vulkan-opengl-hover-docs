[**VK_KHR_external_semaphore_win32**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_external_semaphore_win32.html) — device extension

## Description

An application using external memory may wish to synchronize access to that memory using semaphores. This extension enables an application to export semaphore payload to and import semaphore payload from Windows handles.

## New Commands

- [vkGetSemaphoreWin32HandleKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetSemaphoreWin32HandleKHR.html)
- [vkImportSemaphoreWin32HandleKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkImportSemaphoreWin32HandleKHR.html)

## New Structures

- [VkImportSemaphoreWin32HandleInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportSemaphoreWin32HandleInfoKHR.html)
- [VkSemaphoreGetWin32HandleInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreGetWin32HandleInfoKHR.html)
- Extending [VkSemaphoreCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreCreateInfo.html):

  - [VkExportSemaphoreWin32HandleInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportSemaphoreWin32HandleInfoKHR.html)
- Extending [VkSubmitInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubmitInfo.html):

  - [VkD3D12FenceSubmitInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkD3D12FenceSubmitInfoKHR.html)

## New Enum Constants

- `VK_KHR_EXTERNAL_SEMAPHORE_WIN32_EXTENSION_NAME`
- `VK_KHR_EXTERNAL_SEMAPHORE_WIN32_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_D3D12\_FENCE\_SUBMIT\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_EXPORT\_SEMAPHORE\_WIN32\_HANDLE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMPORT\_SEMAPHORE\_WIN32\_HANDLE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SEMAPHORE\_GET\_WIN32\_HANDLE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
