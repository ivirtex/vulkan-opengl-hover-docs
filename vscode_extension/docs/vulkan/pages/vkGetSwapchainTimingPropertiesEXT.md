[**vkGetSwapchainTimingPropertiesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetSwapchainTimingPropertiesEXT.html) — Obtain the display timing properties of the PE's display

The implementation maintains an internal monotonically increasing counter which updates when the presentation engine’s timing properties are modified.

To query the presentation engine’s current timing properties for a given swapchain, call:

```c
// Provided by VK_EXT_present_timing
VkResult vkGetSwapchainTimingPropertiesEXT(
    VkDevice device,
    VkSwapchainKHR swapchain,
    VkSwapchainTimingPropertiesEXT* pSwapchainTimingProperties,
    uint64_t* pSwapchainTimingPropertiesCounter);
```

## Parameters

- `device` is the device associated with `swapchain`.
- `swapchain` is the swapchain to obtain timing properties for.
- `pSwapchainTimingProperties` is a pointer to an instance of the [VkSwapchainTimingPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainTimingPropertiesEXT.html) structure.
- `pSwapchainTimingPropertiesCounter` is `NULL` or a pointer to a 64-bit unsigned integer set by the implementation to the current value of the swapchain’s internal timing properties counter.

## Description

If `vkGetSwapchainTimingPropertiesEXT` returns [VK\_NOT\_READY](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html), the implementation was not able to determine the current refresh cycle duration. Some platforms **may** not provide timing properties until after at least one image has been presented to the `swapchain`. If timing properties change for the `swapchain`, these platforms **may** not provide updated results until after at least one additional image has been presented to the `swapchain`.

### Host Synchronization

- Host access to `swapchain` **must** be externally synchronized

### Return Codes

On success, this command returns

`VK_NOT_READY`, `VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_SURFACE_LOST_KHR`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_present\_timing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_present_timing.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkSwapchainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainKHR.html), [VkSwapchainTimingPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainTimingPropertiesEXT.html)
