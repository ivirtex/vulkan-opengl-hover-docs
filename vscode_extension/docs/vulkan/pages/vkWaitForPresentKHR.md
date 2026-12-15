[**vkWaitForPresentKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkWaitForPresentKHR.html) — Wait for presentation

When the [`presentWait`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-presentWait) feature is enabled, an application **can** wait for an image to be presented to the user by first specifying a presentId for the target presentation by adding a [VkPresentIdKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentIdKHR.html) structure to the `pNext` chain of the [VkPresentInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentInfoKHR.html) structure and then waiting for that presentation to complete by calling:

```c
// Provided by VK_KHR_present_wait
VkResult vkWaitForPresentKHR(
    VkDevice device,
    VkSwapchainKHR swapchain,
    uint64_t presentId,
    uint64_t timeout);
```

## Parameters

- `device` is the device associated with `swapchain`.
- `swapchain` is the non-retired swapchain on which an image was queued for presentation.
- `presentId` is the presentation presentId to wait for.
- `timeout` is the timeout period in units of nanoseconds. `timeout` is adjusted to the closest value allowed by the implementation-dependent timeout accuracy, which **may** be substantially longer than one nanosecond, and **may** be longer than the requested period.

## Description

The call to `vkWaitForPresentKHR` will block until either the presentId associated with `swapchain` is greater than or equal to `presentId`, or `timeout` nanoseconds passes. When the swapchain becomes OUT\_OF\_DATE, the call will either return [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) (if the image was delivered to the presentation engine and may have been presented to the user) or will return early with status [VK\_ERROR\_OUT\_OF\_DATE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) (if the image could not be presented to the user).

There is no requirement for any precise timing relationship between the presentation of the image to the user and the update of the presentId value, but implementations **should** make this as close as possible to the presentation of the first pixel in the next image being presented to the user.

For [VK\_PRESENT\_MODE\_MAILBOX\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentModeKHR.html) (or other present mode where images may be replaced in the presentation queue) any wait of this type associated with such an image **must** be signaled no later than a wait associated with the replacing image would be signaled.

As an exception to the normal rules for objects which are externally synchronized, the `swapchain` passed to `vkWaitForPresentKHR` **may** be simultaneously used by other threads in calls to functions other than [vkDestroySwapchainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroySwapchainKHR.html). Access to the swapchain data associated with this extension **must** be atomic within the implementation.

### Valid Usage

- `swapchain` **must** not be in the retired state
- The [`presentWait`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-presentWait) feature **must** be enabled

### Host Synchronization

- Host access to `swapchain` **must** be externally synchronized

### Return Codes

On success, this command returns

`VK_SUBOPTIMAL_KHR`, `VK_SUCCESS`, `VK_TIMEOUT`

On failure, this command returns

`VK_ERROR_DEVICE_LOST`, `VK_ERROR_FULL_SCREEN_EXCLUSIVE_MODE_LOST_EXT`, `VK_ERROR_OUT_OF_DATE_KHR`, `VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_SURFACE_LOST_KHR`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_KHR\_present\_wait](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_present_wait.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkSwapchainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainKHR.html)
