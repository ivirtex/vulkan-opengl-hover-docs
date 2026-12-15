[**vkRegisterDeviceEventEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkRegisterDeviceEventEXT.html) — Signal a fence when a device event occurs

To create a fence that will be signaled when an event occurs on a device, call:

```c
// Provided by VK_EXT_display_control
VkResult vkRegisterDeviceEventEXT(
    VkDevice device,
    const VkDeviceEventInfoEXT* pDeviceEventInfo,
    const VkAllocationCallbacks* pAllocator,
    VkFence* pFence);
```

## Parameters

- `device` is a logical device on which the event **may** occur.
- `pDeviceEventInfo` is a pointer to a [VkDeviceEventInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceEventInfoEXT.html) structure describing the event of interest to the application.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.
- `pFence` is a pointer to a handle in which the resulting fence object is returned.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_display\_control](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_display_control.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkDeviceEventInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceEventInfoEXT.html), [VkFence](https://docs.vulkan.org/refpages/latest/refpages/source/VkFence.html)
