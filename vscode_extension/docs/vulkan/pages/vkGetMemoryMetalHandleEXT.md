[**vkGetMemoryMetalHandleEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetMemoryMetalHandleEXT.html) — Get a Metal handle for a memory object

To export a Metal handle representing the payload of a Vulkan device memory object, call:

```c
// Provided by VK_EXT_external_memory_metal
VkResult vkGetMemoryMetalHandleEXT(
    VkDevice device,
    const VkMemoryGetMetalHandleInfoEXT* pGetMetalHandleInfo,
    void** pHandle);
```

## Parameters

- `device` is the logical device that created the device memory being exported.
- `pGetMetalHandleInfo` is a pointer to a [VkMemoryGetMetalHandleInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryGetMetalHandleInfoEXT.html) structure containing parameters of the export operation.
- `pHandle` will return the Metal handle representing the payload of the device memory object.

## Description

Unless the app retains the handle object returned by the call, the lifespan will be the same as the associated `VkDeviceMemory`.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_TOO_MANY_OBJECTS`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_external\_memory\_metal](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_external_memory_metal.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkMemoryGetMetalHandleInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryGetMetalHandleInfoEXT.html)
