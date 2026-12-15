[**vkSetLatencySleepModeNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetLatencySleepModeNV.html) — Enable or Disable low latency mode on a swapchain

To enable or disable low latency mode on a swapchain, call:

```c
// Provided by VK_NV_low_latency2
VkResult vkSetLatencySleepModeNV(
    VkDevice device,
    VkSwapchainKHR swapchain,
    const VkLatencySleepModeInfoNV* pSleepModeInfo);
```

## Parameters

- `device` is the device associated with `swapchain`.
- `swapchain` is the swapchain to enable or disable low latency mode on.
- `pSleepModeInfo` is `NULL` or a pointer to a [VkLatencySleepModeInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencySleepModeInfoNV.html) structure specifying the parameters of the latency sleep mode.

## Description

If `pSleepModeInfo` is `NULL`, `vkSetLatencySleepModeNV` will disable low latency mode, low latency boost, and set the minimum present interval previously specified by [VkLatencySleepModeInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencySleepModeInfoNV.html) to zero on `swapchain`. As an exception to the normal rules for objects which are externally synchronized, the swapchain passed to `vkSetLatencySleepModeNV` **may** be simultaneously used by other threads in calls to functions other than [vkDestroySwapchainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroySwapchainKHR.html). Access to the swapchain data associated with this extension **must** be atomic within the implementation.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_INITIALIZATION_FAILED`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_NV\_low\_latency2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_low_latency2.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkLatencySleepModeInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencySleepModeInfoNV.html), [VkSwapchainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainKHR.html)
