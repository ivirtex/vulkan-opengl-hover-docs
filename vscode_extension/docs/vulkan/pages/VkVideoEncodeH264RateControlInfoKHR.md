[**VkVideoEncodeH264RateControlInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264RateControlInfoKHR.html) — Structure describing H.264 stream rate control parameters

The `VkVideoEncodeH264RateControlInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_video_encode_h264
typedef struct VkVideoEncodeH264RateControlInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkVideoEncodeH264RateControlFlagsKHR flags;
    uint32_t gopFrameCount;
    uint32_t idrPeriod;
    uint32_t consecutiveBFrameCount;
    uint32_t temporalLayerCount;
} VkVideoEncodeH264RateControlInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkVideoEncodeH264RateControlFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264RateControlFlagBitsKHR.html) specifying H.264 rate control flags.
- `gopFrameCount` is the number of frames within a [group of pictures (GOP)](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h264-gop) intended to be used by the application. If it is 0, the rate control algorithm **may** assume an implementation-dependent GOP length. If it is `UINT32_MAX`, the GOP length is treated as infinite.
- `idrPeriod` is the interval, in terms of number of frames, between two [IDR frames](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h264-idr-pic) (see [IDR period](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h264-idr-period)). If it is 0, the rate control algorithm **may** assume an implementation-dependent IDR period. If it is `UINT32_MAX`, the IDR period is treated as infinite.
- `consecutiveBFrameCount` is the number of consecutive B frames between I and/or P frames within the [GOP](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h264-gop).
- `temporalLayerCount` specifies the number of H.264 temporal layers that the application intends to use.

## Description

When an instance of this structure is included in the `pNext` chain of the [VkVideoCodingControlInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodingControlInfoKHR.html) structure passed to the [vkCmdControlVideoCodingKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdControlVideoCodingKHR.html) command, and [VkVideoCodingControlInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodingControlInfoKHR.html)::`flags` includes [VK\_VIDEO\_CODING\_CONTROL\_ENCODE\_RATE\_CONTROL\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodingControlFlagBitsKHR.html), the parameters in this structure are used as guidance for the implementation’s rate control algorithm (see [Video Coding Control](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-coding-control)).

If `flags` includes [VK\_VIDEO\_ENCODE\_H264\_RATE\_CONTROL\_ATTEMPT\_HRD\_COMPLIANCE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264RateControlFlagBitsKHR.html), then the rate control state is reset to an initial state to meet HRD compliance requirements. Otherwise the new rate control state **may** be applied without a reset depending on the implementation and the specified rate control parameters.

> It would be possible to infer the picture type to be used when encoding a frame, on the basis of the values provided for `consecutiveBFrameCount`, `idrPeriod`, and `gopFrameCount`, but this inferred picture type will not be used by implementations to override the picture type provided to the video encode operation.

### Valid Usage

- If [VkVideoEncodeH264CapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264CapabilitiesKHR.html)::`flags`, as returned by [vkGetPhysicalDeviceVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoCapabilitiesKHR.html) for the used video profile, does not include [VK\_VIDEO\_ENCODE\_H264\_CAPABILITY\_HRD\_COMPLIANCE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264CapabilityFlagBitsKHR.html), then `flags` **must** not contain [VK\_VIDEO\_ENCODE\_H264\_RATE\_CONTROL\_ATTEMPT\_HRD\_COMPLIANCE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264RateControlFlagBitsKHR.html)
- If `flags` contains [VK\_VIDEO\_ENCODE\_H264\_RATE\_CONTROL\_REFERENCE\_PATTERN\_FLAT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264RateControlFlagBitsKHR.html) or [VK\_VIDEO\_ENCODE\_H264\_RATE\_CONTROL\_REFERENCE\_PATTERN\_DYADIC\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264RateControlFlagBitsKHR.html), then it **must** also contain [VK\_VIDEO\_ENCODE\_H264\_RATE\_CONTROL\_REGULAR\_GOP\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264RateControlFlagBitsKHR.html)
- If `flags` contains [VK\_VIDEO\_ENCODE\_H264\_RATE\_CONTROL\_REFERENCE\_PATTERN\_FLAT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264RateControlFlagBitsKHR.html), then it **must** not also contain [VK\_VIDEO\_ENCODE\_H264\_RATE\_CONTROL\_REFERENCE\_PATTERN\_DYADIC\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264RateControlFlagBitsKHR.html)
- If `flags` contains [VK\_VIDEO\_ENCODE\_H264\_RATE\_CONTROL\_REGULAR\_GOP\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264RateControlFlagBitsKHR.html), then `gopFrameCount` **must** be greater than `0`
- If `idrPeriod` is not `0`, then it **must** be greater than or equal to `gopFrameCount`
- If `consecutiveBFrameCount` is not `0`, then it **must** be less than `gopFrameCount`

## See Also

[VK\_KHR\_video\_encode\_h264](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_h264.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkVideoEncodeH264RateControlFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264RateControlFlagsKHR.html)
