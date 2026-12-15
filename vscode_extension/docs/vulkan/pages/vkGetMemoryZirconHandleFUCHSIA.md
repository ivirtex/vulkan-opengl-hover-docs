[**vkGetMemoryZirconHandleFUCHSIA**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetMemoryZirconHandleFUCHSIA.html) — Get a Zircon handle for an external memory object

To export device memory as a Zircon handle that can be used by another instance, device, or process, retrieve the handle to the [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html) using the command:

```c
// Provided by VK_FUCHSIA_external_memory
VkResult vkGetMemoryZirconHandleFUCHSIA(
    VkDevice device,
    const VkMemoryGetZirconHandleInfoFUCHSIA* pGetZirconHandleInfo,
    zx_handle_t* pZirconHandle);
```

## Parameters

- `device` is the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).
- `pGetZirconHandleInfo` is a pointer to a [VkMemoryGetZirconHandleInfoFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryGetZirconHandleInfoFUCHSIA.html) structure.
- `pZirconHandle` is a pointer to a `zx_handle_t` which holds the resulting Zircon handle.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_TOO_MANY_OBJECTS`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_FUCHSIA\_external\_memory](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FUCHSIA_external_memory.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkMemoryGetZirconHandleInfoFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryGetZirconHandleInfoFUCHSIA.html)
