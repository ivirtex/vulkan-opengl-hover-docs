[**vkDestroyExternalComputeQueueNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyExternalComputeQueueNV.html) — Destroys an external queue.

To destroy a previously created external compute queue, call:

```c
// Provided by VK_NV_external_compute_queue
void vkDestroyExternalComputeQueueNV(
    VkDevice device,
    VkExternalComputeQueueNV externalQueue,
    const VkAllocationCallbacks* pAllocator);
```

## Parameters

- `device` is the logical device that destroys the external queue.
- `externalQueue` is the [VkExternalComputeQueueNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalComputeQueueNV.html) to destroy.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.

## See Also

[VK\_NV\_external\_compute\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_external_compute_queue.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkExternalComputeQueueNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalComputeQueueNV.html)
