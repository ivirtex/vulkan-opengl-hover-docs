[**vkImportFenceFdKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkImportFenceFdKHR.html) — Import a fence from a POSIX file descriptor

To import a fence payload from a POSIX file descriptor, call:

```c
// Provided by VK_KHR_external_fence_fd
VkResult vkImportFenceFdKHR(
    VkDevice device,
    const VkImportFenceFdInfoKHR* pImportFenceFdInfo);
```

## Parameters

- `device` is the logical device that created the fence.
- `pImportFenceFdInfo` is a pointer to a [VkImportFenceFdInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportFenceFdInfoKHR.html) structure specifying the fence and import parameters.

## Description

Importing a fence payload from a file descriptor transfers ownership of the file descriptor from the application to the Vulkan implementation. The application **must** not perform any operations on the file descriptor after a successful import.

Applications **can** import the same fence payload into multiple instances of Vulkan, into the same instance from which it was exported, and multiple times into a given Vulkan instance.

### Valid Usage

- `fence` **must** not be associated with any queue command that has not yet completed execution on that queue

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_INVALID_EXTERNAL_HANDLE`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_KHR\_external\_fence\_fd](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_external_fence_fd.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkImportFenceFdInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportFenceFdInfoKHR.html)
