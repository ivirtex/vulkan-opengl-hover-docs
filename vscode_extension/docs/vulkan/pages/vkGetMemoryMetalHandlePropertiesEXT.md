[**vkGetMemoryMetalHandlePropertiesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetMemoryMetalHandlePropertiesEXT.html) — Get Properties of External Memory Metal Handles

Metal memory handles compatible with Vulkan **may** also be created by non-Vulkan APIs using methods beyond the scope of the Specification. To determine the correct parameters to use when importing such handles, call:

```c
// Provided by VK_EXT_external_memory_metal
VkResult vkGetMemoryMetalHandlePropertiesEXT(
    VkDevice device,
    VkExternalMemoryHandleTypeFlagBits handleType,
    const void* pHandle,
    VkMemoryMetalHandlePropertiesEXT* pMemoryMetalHandleProperties);
```

## Parameters

- `device` is the logical device that will be importing `pHandle`.
- `handleType` is a [VkExternalMemoryHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBits.html) value specifying the type of the handle `pHandle`.
- `pHandle` is the handle which will be imported.
- `pMemoryMetalHandleProperties` is a pointer to a [VkMemoryMetalHandlePropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryMetalHandlePropertiesEXT.html) structure in which properties of `pHandle` are returned.

### Valid Usage

- `pHandle` **must** point to a valid id&lt;MTLBuffer&gt;, id&lt;MTLTexture&gt; or id&lt;MTLDevice&gt;
- `handleType` **must** be [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_MTLBUFFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsKHR.html), [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_MTLTEXTURE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsKHR.html) or [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_MTLHEAP\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsKHR.html)

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_INVALID_EXTERNAL_HANDLE`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_external\_memory\_metal](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_external_memory_metal.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkExternalMemoryHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBits.html), [VkMemoryMetalHandlePropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryMetalHandlePropertiesEXT.html)
