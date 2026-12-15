[**vkCreateExternalComputeQueueNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateExternalComputeQueueNV.html) — Create an external compute queue for use by a compatible external API.

To create an external compute queue for use by compatible external APIs, call:

```c
// Provided by VK_NV_external_compute_queue
VkResult vkCreateExternalComputeQueueNV(
    VkDevice device,
    const VkExternalComputeQueueCreateInfoNV* pCreateInfo,
    const VkAllocationCallbacks* pAllocator,
    VkExternalComputeQueueNV* pExternalQueue);
```

## Parameters

- `device` is the VkDevice that the external queue will be a part of.
- `pCreateInfo` is a pointer to a [VkExternalComputeQueueCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalComputeQueueCreateInfoNV.html) structure specifying configuration info for creating the external queue.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.
- `pExternalQueue` is a pointer to a [VkExternalComputeQueueNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalComputeQueueNV.html) object that will be filled with the handle for the created external queue.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_TOO_MANY_OBJECTS`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_NV\_external\_compute\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_external_compute_queue.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkExternalComputeQueueCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalComputeQueueCreateInfoNV.html), [VkExternalComputeQueueNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalComputeQueueNV.html)
