[**vkGetLatencyTimingsNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetLatencyTimingsNV.html) — Get latency marker results

To get an array containing the newest collected latency data, call:

```c
// Provided by VK_NV_low_latency2
void vkGetLatencyTimingsNV(
    VkDevice device,
    VkSwapchainKHR swapchain,
    VkGetLatencyMarkerInfoNV* pLatencyMarkerInfo);
```

## Parameters

- `device` is the device associated with `swapchain`.
- `swapchain` is the swapchain to return data from.
- `pLatencyMarkerInfo` is a pointer to a [VkGetLatencyMarkerInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGetLatencyMarkerInfoNV.html) structure specifying the parameters for returning latency information.

## Description

The timings returned by `vkGetLatencyTimingsNV` contain the timestamps requested from [vkSetLatencyMarkerNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetLatencyMarkerNV.html) and additional implementation-specific markers defined in [VkLatencyTimingsFrameReportNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyTimingsFrameReportNV.html).

## See Also

[VK\_NV\_low\_latency2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_low_latency2.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkGetLatencyMarkerInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGetLatencyMarkerInfoNV.html), [VkSwapchainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainKHR.html)
