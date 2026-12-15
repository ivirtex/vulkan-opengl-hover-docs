[**vkSetSwapchainPresentTimingQueueSizeEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetSwapchainPresentTimingQueueSizeEXT.html) — Allocate memory for the swapchain-internal timing results queue

In order to collect timing information about presentation, a swapchain needs an internal queue to store asynchronously updated results until applications collect them.

To allocate the swapchain’s internal timing results queue, call:

```c
// Provided by VK_EXT_present_timing
VkResult vkSetSwapchainPresentTimingQueueSizeEXT(
    VkDevice device,
    VkSwapchainKHR swapchain,
    uint32_t size);
```

## Parameters

- `device` is the device associated with `swapchain`.
- `swapchain` is the swapchain to allocate a results queue for.
- `size` is the requested number of slots in the internal results queue.

## Description

If this function is called multiple times, the internal queue is reallocated to fit the new `size`. If the new `size` is less than the current number of outstanding results, [VK\_NOT\_READY](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) is returned and no allocation is performed.

### Valid Usage

- `swapchain` **must** have been created with `VkSwapchainCreateInfoKHR`::`flags` containing [VK\_SWAPCHAIN\_CREATE\_PRESENT\_TIMING\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateFlagBitsKHR.html)

### Host Synchronization

- Host access to `swapchain` **must** be externally synchronized

### Return Codes

On success, this command returns

`VK_NOT_READY`, `VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_present\_timing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_present_timing.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkSwapchainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainKHR.html)
