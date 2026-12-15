[**vkCreateQueryPool**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateQueryPool.html) — Create a new query pool object

To create a query pool, call:

```c
// Provided by VK_VERSION_1_0
VkResult vkCreateQueryPool(
    VkDevice device,
    const VkQueryPoolCreateInfo* pCreateInfo,
    const VkAllocationCallbacks* pAllocator,
    VkQueryPool* pQueryPool);
```

## Parameters

- `device` is the logical device that creates the query pool.
- `pCreateInfo` is a pointer to a [VkQueryPoolCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolCreateInfo.html) structure containing the number and type of queries to be managed by the pool.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.
- `pQueryPool` is a pointer to a [VkQueryPool](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPool.html) handle in which the resulting query pool object is returned.

### Valid Usage

- `device` **must** support at least one queue family with one of the [VK\_QUEUE\_VIDEO\_ENCODE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html), [VK\_QUEUE\_VIDEO\_DECODE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html), [VK\_QUEUE\_COMPUTE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html), or [VK\_QUEUE\_GRAPHICS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html) capabilities

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkQueryPool](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPool.html), [VkQueryPoolCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolCreateInfo.html)
