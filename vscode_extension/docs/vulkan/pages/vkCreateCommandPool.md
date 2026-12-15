[**vkCreateCommandPool**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateCommandPool.html) — Create a new command pool object

To create a command pool, call:

```c
// Provided by VK_VERSION_1_0
VkResult vkCreateCommandPool(
    VkDevice device,
    const VkCommandPoolCreateInfo* pCreateInfo,
    const VkAllocationCallbacks* pAllocator,
    VkCommandPool* pCommandPool);
```

## Parameters

- `device` is the logical device that creates the command pool.
- `pCreateInfo` is a pointer to a [VkCommandPoolCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandPoolCreateInfo.html) structure specifying the state of the command pool object.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.
- `pCommandPool` is a pointer to a [VkCommandPool](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandPool.html) handle in which the created pool is returned.

### Valid Usage

- `pCreateInfo->queueFamilyIndex` **must** be the index of a queue family available in the logical device `device`

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkCommandPool](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandPool.html), [VkCommandPoolCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandPoolCreateInfo.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)
