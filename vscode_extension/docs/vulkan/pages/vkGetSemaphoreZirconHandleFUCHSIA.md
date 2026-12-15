[**vkGetSemaphoreZirconHandleFUCHSIA**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetSemaphoreZirconHandleFUCHSIA.html) — Get a Zircon event handle for a semaphore

To export a Zircon event handle representing the payload of a semaphore, call:

```c
// Provided by VK_FUCHSIA_external_semaphore
VkResult vkGetSemaphoreZirconHandleFUCHSIA(
    VkDevice device,
    const VkSemaphoreGetZirconHandleInfoFUCHSIA* pGetZirconHandleInfo,
    zx_handle_t* pZirconHandle);
```

## Parameters

- `device` is the logical device that created the semaphore being exported.
- `pGetZirconHandleInfo` is a pointer to a [VkSemaphoreGetZirconHandleInfoFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreGetZirconHandleInfoFUCHSIA.html) structure containing parameters of the export operation.
- `pZirconHandle` will return the Zircon event handle representing the semaphore payload.

## Description

Each call to `vkGetSemaphoreZirconHandleFUCHSIA` **must** create a Zircon event handle and transfer ownership of it to the application. To avoid leaking resources, the application **must** release ownership of the Zircon event handle when it is no longer needed.

> Ownership can be released in many ways. For example, the application can call zx\_handle\_close() on the file descriptor, or transfer ownership back to Vulkan by using the file descriptor to import a semaphore payload.

Exporting a Zircon event handle from a semaphore **may** have side effects depending on the transference of the specified handle type, as described in [Importing Semaphore State](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-semaphores-importing).

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_TOO_MANY_OBJECTS`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_FUCHSIA\_external\_semaphore](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FUCHSIA_external_semaphore.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkSemaphoreGetZirconHandleInfoFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreGetZirconHandleInfoFUCHSIA.html)
