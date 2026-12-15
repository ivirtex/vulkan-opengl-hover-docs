[**vkGetFenceFdKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetFenceFdKHR.html) — Get a POSIX file descriptor handle for a fence

To export a POSIX file descriptor representing the payload of a fence, call:

```c
// Provided by VK_KHR_external_fence_fd
VkResult vkGetFenceFdKHR(
    VkDevice device,
    const VkFenceGetFdInfoKHR* pGetFdInfo,
    int* pFd);
```

## Parameters

- `device` is the logical device that created the fence being exported.
- `pGetFdInfo` is a pointer to a [VkFenceGetFdInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFenceGetFdInfoKHR.html) structure containing parameters of the export operation.
- `pFd` will return the file descriptor representing the fence payload.

## Description

Each call to `vkGetFenceFdKHR` **must** create a new file descriptor and transfer ownership of it to the application. To avoid leaking resources, the application **must** release ownership of the file descriptor when it is no longer needed.

> Ownership can be released in many ways. For example, the application can call `close`() on the file descriptor, or transfer ownership back to Vulkan by using the file descriptor to import a fence payload.

If `pGetFdInfo->handleType` is [VK\_EXTERNAL\_FENCE\_HANDLE\_TYPE\_SYNC\_FD\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFenceHandleTypeFlagBitsKHR.html) and the fence is signaled at the time `vkGetFenceFdKHR` is called, `pFd` **may** return the value `-1` instead of a valid file descriptor.

Where supported by the operating system, the implementation **must** set the file descriptor to be closed automatically when an `execve` system call is made.

Exporting a file descriptor from a fence **may** have side effects depending on the transference of the specified handle type, as described in [Importing Fence State](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-fences-importing).

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_TOO_MANY_OBJECTS`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_KHR\_external\_fence\_fd](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_external_fence_fd.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkFenceGetFdInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFenceGetFdInfoKHR.html)
