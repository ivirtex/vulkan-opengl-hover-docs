[**vkCreateFence**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateFence.html) — Create a new fence object

To create a fence, call:

```c
// Provided by VK_VERSION_1_0
VkResult vkCreateFence(
    VkDevice device,
    const VkFenceCreateInfo* pCreateInfo,
    const VkAllocationCallbacks* pAllocator,
    VkFence* pFence);
```

## Parameters

- `device` is the logical device that creates the fence.
- `pCreateInfo` is a pointer to a [VkFenceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkFenceCreateInfo.html) structure containing information about how the fence is to be created.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.
- `pFence` is a pointer to a handle in which the resulting fence object is returned.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkFence](https://docs.vulkan.org/refpages/latest/refpages/source/VkFence.html), [VkFenceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkFenceCreateInfo.html)
