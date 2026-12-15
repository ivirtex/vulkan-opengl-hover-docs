[**vkGetMemoryFdKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetMemoryFdKHR.html) — Get a POSIX file descriptor for a memory object

To export a POSIX file descriptor referencing the payload of a Vulkan device memory object, call:

```c
// Provided by VK_KHR_external_memory_fd
VkResult vkGetMemoryFdKHR(
    VkDevice device,
    const VkMemoryGetFdInfoKHR* pGetFdInfo,
    int* pFd);
```

## Parameters

- `device` is the logical device that created the device memory being exported.
- `pGetFdInfo` is a pointer to a [VkMemoryGetFdInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryGetFdInfoKHR.html) structure containing parameters of the export operation.
- `pFd` will return a file descriptor referencing the payload of the device memory object.

## Description

Each call to `vkGetMemoryFdKHR` **must** create a new file descriptor holding a reference to the memory object’s payload and transfer ownership of the file descriptor to the application. To avoid leaking resources, the application **must** release ownership of the file descriptor using the `close` system call when it is no longer needed, or by importing a Vulkan memory object from it. Where supported by the operating system, the implementation **must** set the file descriptor to be closed automatically when an `execve` system call is made.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_TOO_MANY_OBJECTS`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_KHR\_external\_memory\_fd](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_external_memory_fd.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkMemoryGetFdInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryGetFdInfoKHR.html)
