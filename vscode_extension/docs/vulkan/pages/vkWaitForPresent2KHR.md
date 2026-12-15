[**vkWaitForPresent2KHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkWaitForPresent2KHR.html) — Wait for presentation

When the `VkSurfaceCapabilitiesPresentWait2KHR` surface capability is present for a given surface, an application **can** wait for an image to be presented to the user by first specifying a `presentId` for the target presentation by adding a `VkPresentId2KHR` structure to the `pNext` chain of the [VkPresentInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentInfoKHR.html) structure and then waiting for that presentation to complete by calling:

```c
// Provided by VK_KHR_present_wait2
VkResult vkWaitForPresent2KHR(
    VkDevice device,
    VkSwapchainKHR swapchain,
    const VkPresentWait2InfoKHR* pPresentWait2Info);
```

## Parameters

- `device` is the device associated with `swapchain`.
- `swapchain` is the non-retired swapchain on which an image was queued for presentation.
- `pPresentWait2Info` is a pointer to a [VkPresentWait2InfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentWait2InfoKHR.html) structure specifying the parameters of the wait.

## Description

`vkWaitForPresent2KHR` waits for the presentation engine to have begun presentation of the presentation request associated with the [VkPresentWait2InfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentWait2InfoKHR.html)::`presentId` on `swapchain`, or for [VkPresentWait2InfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentWait2InfoKHR.html)::`timeout` to have expired.

The wait request will complete when the timeout expires, or after the corresponding presentation request has either taken effect within the presentation engine or has been replaced without presentation.

The timing relationship between the presentation of the image to the user and the wait request completing is implementation-dependent due to variations in window system implementations.

If the `swapchain` becomes [VK\_ERROR\_OUT\_OF\_DATE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) either before or during this call, the call **may** either return [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) (if the image was delivered to the presentation engine and **may** have been presented to the user) or return early with status [VK\_ERROR\_OUT\_OF\_DATE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) (if the image could not be presented to the user).

As an exception to the normal rules for objects which are externally synchronized, the `swapchain` passed to `vkWaitForPresent2KHR` **may** be simultaneously used by other threads in calls to functions other than [vkDestroySwapchainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroySwapchainKHR.html). Access to the swapchain data associated with this extension **must** be atomic within the implementation.

### Valid Usage

- The [`presentWait2`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-presentWait2) feature **must** be enabled
- The [VkSurfaceCapabilitiesPresentWait2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCapabilitiesPresentWait2KHR.html) surface capability **must** be present for the underlying surface
- The swapchain **must** have been created with [VK\_SWAPCHAIN\_CREATE\_PRESENT\_WAIT\_2\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateFlagBitsKHR.html) bit set in the [VkSwapchainCreateFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateFlagBitsKHR.html) field
- The `presentId` value **must** have been associated with a [vkQueuePresentKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueuePresentKHR.html) request on the `swapchain` which returned a non-error value

### Host Synchronization

- Host access to `swapchain` **must** be externally synchronized

### Return Codes

On success, this command returns

`VK_SUBOPTIMAL_KHR`, `VK_SUCCESS`, `VK_TIMEOUT`

On failure, this command returns

`VK_ERROR_DEVICE_LOST`, `VK_ERROR_FULL_SCREEN_EXCLUSIVE_MODE_LOST_EXT`, `VK_ERROR_OUT_OF_DATE_KHR`, `VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_SURFACE_LOST_KHR`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_KHR\_present\_wait2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_present_wait2.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkPresentWait2InfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentWait2InfoKHR.html), [VkSwapchainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainKHR.html)
