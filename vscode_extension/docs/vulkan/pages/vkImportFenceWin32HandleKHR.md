[**vkImportFenceWin32HandleKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkImportFenceWin32HandleKHR.html) — Import a fence from a Windows HANDLE

To import a fence payload from a Windows handle, call:

```c
// Provided by VK_KHR_external_fence_win32
VkResult vkImportFenceWin32HandleKHR(
    VkDevice device,
    const VkImportFenceWin32HandleInfoKHR* pImportFenceWin32HandleInfo);
```

## Parameters

- `device` is the logical device that created the fence.
- `pImportFenceWin32HandleInfo` is a pointer to a [VkImportFenceWin32HandleInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportFenceWin32HandleInfoKHR.html) structure specifying the fence and import parameters.

## Description

Importing a fence payload from Windows handles does not transfer ownership of the handle to the Vulkan implementation. For handle types defined as NT handles, the application **must** release ownership using the `CloseHandle` system call when the handle is no longer needed.

Applications **can** import the same fence payload into multiple instances of Vulkan, into the same instance from which it was exported, and multiple times into a given Vulkan instance.

### Valid Usage

- `fence` **must** not be associated with any queue command that has not yet completed execution on that queue

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_INVALID_EXTERNAL_HANDLE`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_KHR\_external\_fence\_win32](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_external_fence_win32.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkImportFenceWin32HandleInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportFenceWin32HandleInfoKHR.html)
