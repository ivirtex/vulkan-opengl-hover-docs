[**vkCreateBufferView**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateBufferView.html) — Create a new buffer view object

To create a buffer view, call:

```c
// Provided by VK_VERSION_1_0
VkResult vkCreateBufferView(
    VkDevice device,
    const VkBufferViewCreateInfo* pCreateInfo,
    const VkAllocationCallbacks* pAllocator,
    VkBufferView* pView);
```

## Parameters

- `device` is the logical device that creates the buffer view.
- `pCreateInfo` is a pointer to a [VkBufferViewCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferViewCreateInfo.html) structure containing parameters to be used to create the buffer view.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.
- `pView` is a pointer to a [VkBufferView](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferView.html) handle in which the resulting buffer view object is returned.

### Valid Usage

- `device` **must** support at least one queue family with one of the [VK\_QUEUE\_COMPUTE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html) or [VK\_QUEUE\_GRAPHICS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html) capabilities

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkBufferView](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferView.html), [VkBufferViewCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferViewCreateInfo.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)
