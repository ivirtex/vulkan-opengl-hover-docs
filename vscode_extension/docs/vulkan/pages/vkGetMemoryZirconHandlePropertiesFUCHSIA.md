[**vkGetMemoryZirconHandlePropertiesFUCHSIA**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetMemoryZirconHandlePropertiesFUCHSIA.html) — Get a Zircon handle properties for an external memory object

To obtain the memoryTypeIndex for the [VkMemoryAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateInfo.html) structure, call `vkGetMemoryZirconHandlePropertiesFUCHSIA`:

```c
// Provided by VK_FUCHSIA_external_memory
VkResult vkGetMemoryZirconHandlePropertiesFUCHSIA(
    VkDevice device,
    VkExternalMemoryHandleTypeFlagBits handleType,
    zx_handle_t zirconHandle,
    VkMemoryZirconHandlePropertiesFUCHSIA* pMemoryZirconHandleProperties);
```

## Parameters

- `device` is the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).
- `handleType` is a [VkExternalMemoryHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBits.html) value specifying the type of `zirconHandle`.
- `zirconHandle` is a `zx_handle_t` (Zircon) handle to the external resource.
- `pMemoryZirconHandleProperties` is a pointer to a [VkMemoryZirconHandlePropertiesFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryZirconHandlePropertiesFUCHSIA.html) structure in which the result will be stored.

### Valid Usage

- `handleType` **must** be [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_ZIRCON\_VMO\_BIT\_FUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsKHR.html)
- `zirconHandle` **must** reference a valid VMO

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_INVALID_EXTERNAL_HANDLE`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_FUCHSIA\_external\_memory](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FUCHSIA_external_memory.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkExternalMemoryHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBits.html), [VkMemoryZirconHandlePropertiesFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryZirconHandlePropertiesFUCHSIA.html)
