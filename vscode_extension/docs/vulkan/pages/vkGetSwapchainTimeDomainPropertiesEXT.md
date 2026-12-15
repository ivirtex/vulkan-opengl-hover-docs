[**vkGetSwapchainTimeDomainPropertiesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetSwapchainTimeDomainPropertiesEXT.html) — Obtain the time domains supported by the PE for the swapchain

The implementation maintains an internal monotonically increasing counter which updates when the presentation engine’s list of supported time domains for a swapchain is modified.

To query the time domains supported by the presentation engine for a given swapchain, call:

```c
// Provided by VK_EXT_present_timing
VkResult vkGetSwapchainTimeDomainPropertiesEXT(
    VkDevice device,
    VkSwapchainKHR swapchain,
    VkSwapchainTimeDomainPropertiesEXT* pSwapchainTimeDomainProperties,
    uint64_t* pTimeDomainsCounter);
```

## Parameters

- `device` is the device associated with `swapchain`.
- `swapchain` is the swapchain to obtain time domain properties for.
- `pSwapchainTimeDomainProperties` is a pointer to an instance of the [VkSwapchainTimeDomainPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainTimeDomainPropertiesEXT.html) structure.
- `pTimeDomainsCounter` is `NULL` or a pointer to a 64-bit unsigned integer set by the implementation to the current value of the swapchain’s internal time domain properties counter.

## Description

If upon return [VkSwapchainTimeDomainPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainTimeDomainPropertiesEXT.html)::`timeDomainCount` is smaller than the number of time domains supported for the given `swapchain`, [VK\_INCOMPLETE](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) will be returned instead of [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) to indicate that not all the available values were returned.

### Host Synchronization

- Host access to `swapchain` **must** be externally synchronized

### Return Codes

On success, this command returns

`VK_INCOMPLETE`, `VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_SURFACE_LOST_KHR`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_present\_timing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_present_timing.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkSwapchainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainKHR.html), [VkSwapchainTimeDomainPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainTimeDomainPropertiesEXT.html)
