[**VkLatencyTimingsFrameReportNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyTimingsFrameReportNV.html) — Structure containing latency data

The [VkLatencyTimingsFrameReportNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyTimingsFrameReportNV.html) structure describes latency data returned by [vkGetLatencyTimingsNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetLatencyTimingsNV.html).

```c
// Provided by VK_NV_low_latency2
typedef struct VkLatencyTimingsFrameReportNV {
    VkStructureType sType;
    void* pNext;
    uint64_t presentID;
    uint64_t inputSampleTimeUs;
    uint64_t simStartTimeUs;
    uint64_t simEndTimeUs;
    uint64_t renderSubmitStartTimeUs;
    uint64_t renderSubmitEndTimeUs;
    uint64_t presentStartTimeUs;
    uint64_t presentEndTimeUs;
    uint64_t driverStartTimeUs;
    uint64_t driverEndTimeUs;
    uint64_t osRenderQueueStartTimeUs;
    uint64_t osRenderQueueEndTimeUs;
    uint64_t gpuRenderStartTimeUs;
    uint64_t gpuRenderEndTimeUs;
} VkLatencyTimingsFrameReportNV;
```

## Members

The members of the [VkLatencyTimingsFrameReportNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyTimingsFrameReportNV.html) structure describe the following:

## Description

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `presentID` is the application-defined identifier of the application-rendered frame described by this structure. It is the same value that the application passes to [vkSetLatencyMarkerNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetLatencyMarkerNV.html) via [VkSetLatencyMarkerInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkSetLatencyMarkerInfoNV.html)::`presentID`. It is not related to presentIds passed via [VkPresentIdKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentIdKHR.html)::`pPresentIds` or [VkPresentId2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentId2KHR.html)::`pPresentIds`.
- `simStartTimeUs` is the timestamp written when `vkSetLatencyMarkerNV` is called with the [VkLatencyMarkerNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyMarkerNV.html) enum [VK\_LATENCY\_MARKER\_SIMULATION\_START\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyMarkerNV.html).
- `simEndTimeUs` is the timestamp written when `vkSetLatencyMarkerNV` is called with the [VkLatencyMarkerNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyMarkerNV.html) enum [VK\_LATENCY\_MARKER\_SIMULATION\_END\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyMarkerNV.html).
- `renderStartTimeUs` is the timestamp written when `vkSetLatencyMarkerNV` is called with the [VkLatencyMarkerNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyMarkerNV.html) enum [VK\_LATENCY\_MARKER\_RENDERSUBMIT\_START\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyMarkerNV.html).
- `renderEndTimeUs` is the timestamp written when `vkSetLatencyMarkerNV` is called with the [VkLatencyMarkerNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyMarkerNV.html) enum [VK\_LATENCY\_MARKER\_RENDERSUBMIT\_END\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyMarkerNV.html).
- `presentStartTimeUs` is the timestamp written when `vkSetLatencyMarkerNV` is called with the [VkLatencyMarkerNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyMarkerNV.html) enum [VK\_LATENCY\_MARKER\_PRESENT\_START\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyMarkerNV.html).
- `presentEndTimeUs` is the timestamp written when `vkSetLatencyMarkerNV` is called with the [VkLatencyMarkerNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyMarkerNV.html) enum [VK\_LATENCY\_MARKER\_PRESENT\_END\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyMarkerNV.html).
- `driverStartTimeUs` is the timestamp written when the first `vkQueueSubmit` for the frame is called.
- `driverEndTimeUs` is the timestamp written when the final `vkQueueSubmit` hands off from the Vulkan Driver.
- `osRenderQueueStartTimeUs` is the timestamp written when the final `vkQueueSubmit` hands off from the Vulkan Driver.
- `osRenderQueueEndTimeUs` is the timestamp written when the first submission reaches the GPU.
- `gpuRenderStartTimeUs` is the timestamp written when the first submission reaches the GPU.
- `gpuRenderEndTimeUs` is the timestamp written when the final submission finishes on the GPU for the frame.

## See Also

[VK\_NV\_low\_latency2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_low_latency2.html), [VkGetLatencyMarkerInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGetLatencyMarkerInfoNV.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
