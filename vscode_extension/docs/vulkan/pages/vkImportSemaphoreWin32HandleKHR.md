[**vkImportSemaphoreWin32HandleKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkImportSemaphoreWin32HandleKHR.html) — Import a semaphore from a Windows HANDLE

To import a semaphore payload from a Windows handle, call:

```c
// Provided by VK_KHR_external_semaphore_win32
VkResult vkImportSemaphoreWin32HandleKHR(
    VkDevice device,
    const VkImportSemaphoreWin32HandleInfoKHR* pImportSemaphoreWin32HandleInfo);
```

## Parameters

- `device` is the logical device that created the semaphore.
- `pImportSemaphoreWin32HandleInfo` is a pointer to a [VkImportSemaphoreWin32HandleInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportSemaphoreWin32HandleInfoKHR.html) structure specifying the semaphore and import parameters.

## Description

Importing a semaphore payload from Windows handles does not transfer ownership of the handle to the Vulkan implementation. For handle types defined as NT handles, the application **must** release ownership using the `CloseHandle` system call when the handle is no longer needed.

Applications **can** import the same semaphore payload into multiple instances of Vulkan, into the same instance from which it was exported, and multiple times into a given Vulkan instance.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_INVALID_EXTERNAL_HANDLE`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_KHR\_external\_semaphore\_win32](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_external_semaphore_win32.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkImportSemaphoreWin32HandleInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportSemaphoreWin32HandleInfoKHR.html)
