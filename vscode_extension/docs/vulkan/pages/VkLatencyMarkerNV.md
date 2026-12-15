[**VkLatencyMarkerNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyMarkerNV.html) — Structure used to mark different points in latency

The [VkLatencyMarkerNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyMarkerNV.html) enum is defined as:

```c
// Provided by VK_NV_low_latency2
typedef enum VkLatencyMarkerNV {
    VK_LATENCY_MARKER_SIMULATION_START_NV = 0,
    VK_LATENCY_MARKER_SIMULATION_END_NV = 1,
    VK_LATENCY_MARKER_RENDERSUBMIT_START_NV = 2,
    VK_LATENCY_MARKER_RENDERSUBMIT_END_NV = 3,
    VK_LATENCY_MARKER_PRESENT_START_NV = 4,
    VK_LATENCY_MARKER_PRESENT_END_NV = 5,
    VK_LATENCY_MARKER_INPUT_SAMPLE_NV = 6,
    VK_LATENCY_MARKER_TRIGGER_FLASH_NV = 7,
    VK_LATENCY_MARKER_OUT_OF_BAND_RENDERSUBMIT_START_NV = 8,
    VK_LATENCY_MARKER_OUT_OF_BAND_RENDERSUBMIT_END_NV = 9,
    VK_LATENCY_MARKER_OUT_OF_BAND_PRESENT_START_NV = 10,
    VK_LATENCY_MARKER_OUT_OF_BAND_PRESENT_END_NV = 11,
} VkLatencyMarkerNV;
```

## Description

The members of the [VkLatencyMarkerNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyMarkerNV.html) are used as arguments for [vkSetLatencyMarkerNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetLatencyMarkerNV.html) in the use cases described below:

- [VK\_LATENCY\_MARKER\_SIMULATION\_START\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyMarkerNV.html) **should** be called at the start of the simulation execution each frame, but after the call to `vkLatencySleepNV`.
- [VK\_LATENCY\_MARKER\_SIMULATION\_END\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyMarkerNV.html) **should** be called at the end of the simulation execution each frame.
- [VK\_LATENCY\_MARKER\_RENDERSUBMIT\_START\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyMarkerNV.html) **should** be called at the beginning of the render submission execution each frame. This **should** be wherever Vulkan API calls are made and **must** not span into asynchronous rendering.
- [VK\_LATENCY\_MARKER\_RENDERSUBMIT\_END\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyMarkerNV.html) **should** be called at the end of the render submission execution each frame.
- [VK\_LATENCY\_MARKER\_PRESENT\_START\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyMarkerNV.html) **should** be called just before the `vkQueuePresentKHR` call requesting presentation of an application-rendered frame.
- [VK\_LATENCY\_MARKER\_PRESENT\_END\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyMarkerNV.html) **should** be called when that `vkQueuePresentKHR` call returns. This may be used to delimit workload submissions between application-rendered frames according to the rules defined in [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#low-latency2-frame-attribution](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#low-latency2-frame-attribution).
- [VK\_LATENCY\_MARKER\_INPUT\_SAMPLE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyMarkerNV.html) **should** be called just before the application gathers input data.
- [VK\_LATENCY\_MARKER\_TRIGGER\_FLASH\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyMarkerNV.html) **should** be called anywhere between [VK\_LATENCY\_MARKER\_SIMULATION\_START\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyMarkerNV.html) and [VK\_LATENCY\_MARKER\_SIMULATION\_END\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyMarkerNV.html) whenever a left mouse click occurs.

> The [VK\_LATENCY\_MARKER\_OUT\_OF\_BAND\_RENDERSUBMIT\_START\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyMarkerNV.html), [VK\_LATENCY\_MARKER\_OUT\_OF\_BAND\_RENDERSUBMIT\_END\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyMarkerNV.html), [VK\_LATENCY\_MARKER\_OUT\_OF\_BAND\_PRESENT\_START\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyMarkerNV.html), and [VK\_LATENCY\_MARKER\_OUT\_OF\_BAND\_PRESENT\_END\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyMarkerNV.html) markers are not intended for use by typical applications. See [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#low-latency2-frame-attribution](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#low-latency2-frame-attribution) for information on how the implementation interprets these markers.

> Intermediate layers, such as frame-generation implementations, **may** defer or replace `vkQueuePresentKHR` calls. Such layers **should** leave the original [VK\_LATENCY\_MARKER\_PRESENT\_START\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyMarkerNV.html) and [VK\_LATENCY\_MARKER\_PRESENT\_END\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyMarkerNV.html) markers in place and emit [VK\_LATENCY\_MARKER\_OUT\_OF\_BAND\_PRESENT\_START\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyMarkerNV.html) and [VK\_LATENCY\_MARKER\_OUT\_OF\_BAND\_PRESENT\_END\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyMarkerNV.html) markers surrounding each of their `vkQueuePresentKHR` calls.

## See Also

[VK\_NV\_low\_latency2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_low_latency2.html), [VkSetLatencyMarkerInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkSetLatencyMarkerInfoNV.html)
