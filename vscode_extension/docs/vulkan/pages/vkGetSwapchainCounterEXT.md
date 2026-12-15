[**vkGetSwapchainCounterEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetSwapchainCounterEXT.html) — Query the current value of a surface counter

The requested counters become active when the first presentation command for the associated swapchain is processed by the presentation engine. To query the value of an active counter, use:

```c
// Provided by VK_EXT_display_control
VkResult vkGetSwapchainCounterEXT(
    VkDevice device,
    VkSwapchainKHR swapchain,
    VkSurfaceCounterFlagBitsEXT counter,
    uint64_t* pCounterValue);
```

## Parameters

- `device` is the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) associated with `swapchain`.
- `swapchain` is the swapchain from which to query the counter value.
- `counter` is a [VkSurfaceCounterFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCounterFlagBitsEXT.html) value specifying the counter to query.
- `pCounterValue` will return the current value of the counter.

## Description

If a counter is not available because the swapchain is out of date, the implementation **may** return [VK\_ERROR\_OUT\_OF\_DATE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html).

### Valid Usage

- One or more present commands on `swapchain` **must** have been processed by the presentation engine

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_DEVICE_LOST`, `VK_ERROR_OUT_OF_DATE_KHR`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_display\_control](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_display_control.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkSurfaceCounterFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCounterFlagBitsEXT.html), [VkSwapchainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainKHR.html)
