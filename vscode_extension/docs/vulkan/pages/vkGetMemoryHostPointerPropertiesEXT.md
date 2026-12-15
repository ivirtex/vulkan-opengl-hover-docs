[**vkGetMemoryHostPointerPropertiesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetMemoryHostPointerPropertiesEXT.html) — Get properties of external memory host pointer

To determine the correct parameters to use when importing host pointers, call:

```c
// Provided by VK_EXT_external_memory_host
VkResult vkGetMemoryHostPointerPropertiesEXT(
    VkDevice device,
    VkExternalMemoryHandleTypeFlagBits handleType,
    const void* pHostPointer,
    VkMemoryHostPointerPropertiesEXT* pMemoryHostPointerProperties);
```

## Parameters

- `device` is the logical device that will be importing `pHostPointer`.
- `handleType` is a [VkExternalMemoryHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBits.html) value specifying the type of the handle `pHostPointer`.
- `pHostPointer` is the host pointer to import from.
- `pMemoryHostPointerProperties` is a pointer to a [VkMemoryHostPointerPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryHostPointerPropertiesEXT.html) structure in which the host pointer properties are returned.

## Description

Implementations **may** return different results if the host pointer is currently imported into device memory. If the import status of the host pointer changes during or after this command, using the returned properties **may** not result in a successful future import.

### Valid Usage

- `handleType` **must** be [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_HOST\_ALLOCATION\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsKHR.html) or [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_HOST\_MAPPED\_FOREIGN\_MEMORY\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsKHR.html)
- `pHostPointer` **must** be a pointer aligned to an integer multiple of `VkPhysicalDeviceExternalMemoryHostPropertiesEXT`::`minImportedHostPointerAlignment`
- If `handleType` is [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_HOST\_ALLOCATION\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsKHR.html), `pHostPointer` **must** be a pointer to host memory
- If `handleType` is [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_HOST\_MAPPED\_FOREIGN\_MEMORY\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsKHR.html), `pHostPointer` **must** be a pointer to host mapped foreign memory

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_INVALID_EXTERNAL_HANDLE`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_external\_memory\_host](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_external_memory_host.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkExternalMemoryHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBits.html), [VkMemoryHostPointerPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryHostPointerPropertiesEXT.html)
