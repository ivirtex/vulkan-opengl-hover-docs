[**vkSetLatencyMarkerNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetLatencyMarkerNV.html) — Pass in marker for timing info

An application **can** provide timestamps at various stages of its frame generation work by calling:

```c
// Provided by VK_NV_low_latency2
void vkSetLatencyMarkerNV(
    VkDevice device,
    VkSwapchainKHR swapchain,
    const VkSetLatencyMarkerInfoNV* pLatencyMarkerInfo);
```

## Parameters

- `device` is the device associated with `swapchain`.
- `swapchain` is the swapchain to capture timestamps on.
- `pSetLatencyMarkerInfo` is a pointer to a [VkSetLatencyMarkerInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkSetLatencyMarkerInfoNV.html) structure specifying the parameters of the marker to set.

## Description

At the beginning and end of simulation and render threads and beginning and end of [vkQueuePresentKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueuePresentKHR.html) calls, `vkSetLatencyMarkerNV` **can** be called to provide timestamps for the application’s reference. These timestamps are returned with a call to [vkGetLatencyTimingsNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetLatencyTimingsNV.html) alongside driver provided timestamps at various points of interest with regards to latency within the application. As an exception to the normal rules for objects which are externally synchronized, the swapchain passed to `vkSetLatencyMarkerNV` **may** be simultaneously used by other threads in calls to functions other than [vkDestroySwapchainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroySwapchainKHR.html). Access to the swapchain data associated with this extension **must** be atomic within the implementation.

## See Also

[VK\_NV\_low\_latency2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_low_latency2.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkSetLatencyMarkerInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkSetLatencyMarkerInfoNV.html), [VkSwapchainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainKHR.html)
