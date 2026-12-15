[**VkVideoEncodeAV1RateControlInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1RateControlInfoKHR.html) — Structure describing AV1 stream rate control parameters

The `VkVideoEncodeAV1RateControlInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_video_encode_av1
typedef struct VkVideoEncodeAV1RateControlInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkVideoEncodeAV1RateControlFlagsKHR flags;
    uint32_t gopFrameCount;
    uint32_t keyFramePeriod;
    uint32_t consecutiveBipredictiveFrameCount;
    uint32_t temporalLayerCount;
} VkVideoEncodeAV1RateControlInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkVideoEncodeAV1RateControlFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1RateControlFlagBitsKHR.html) specifying AV1 rate control flags.
- `gopFrameCount` is the number of frames within a [group of pictures (GOP)](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-gop) intended to be used by the application. If it is set to 0, the rate control algorithm **may** assume an implementation-dependent GOP length. If it is set to `UINT32_MAX`, the GOP length is treated as infinite.
- `keyFramePeriod` is the interval, in terms of number of frames, between two frames with the AV1 frame type `STD_VIDEO_AV1_FRAME_TYPE_KEY` (see [key frame period](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-key-frame-period)). If it is set to 0, the rate control algorithm **may** assume an implementation-dependent key frame period. If it is set to `UINT32_MAX`, the key frame period is treated as infinite.
- `consecutiveBipredictiveFrameCount` is the number of consecutive frames encoded with [VK\_VIDEO\_ENCODE\_AV1\_RATE\_CONTROL\_GROUP\_BIPREDICTIVE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1RateControlGroupKHR.html) between frames encoded with other [rate control groups](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-rate-control-group) within the [GOP](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-gop).
- `temporalLayerCount` specifies the number of AV1 temporal layers that the application intends to use.

## Description

When an instance of this structure is included in the `pNext` chain of the [VkVideoCodingControlInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodingControlInfoKHR.html) structure passed to the [vkCmdControlVideoCodingKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdControlVideoCodingKHR.html) command, and [VkVideoCodingControlInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodingControlInfoKHR.html)::`flags` includes [VK\_VIDEO\_CODING\_CONTROL\_ENCODE\_RATE\_CONTROL\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodingControlFlagBitsKHR.html), the parameters in this structure are used as guidance for the implementation’s rate control algorithm (see [Video Coding Control](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-coding-control)).

### Valid Usage

- If `flags` contains [VK\_VIDEO\_ENCODE\_AV1\_RATE\_CONTROL\_REFERENCE\_PATTERN\_FLAT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1RateControlFlagBitsKHR.html) or [VK\_VIDEO\_ENCODE\_AV1\_RATE\_CONTROL\_REFERENCE\_PATTERN\_DYADIC\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1RateControlFlagBitsKHR.html), then it **must** also contain [VK\_VIDEO\_ENCODE\_AV1\_RATE\_CONTROL\_REGULAR\_GOP\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1RateControlFlagBitsKHR.html)
- If `flags` contains [VK\_VIDEO\_ENCODE\_AV1\_RATE\_CONTROL\_REFERENCE\_PATTERN\_FLAT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1RateControlFlagBitsKHR.html), then it **must** not also contain [VK\_VIDEO\_ENCODE\_AV1\_RATE\_CONTROL\_REFERENCE\_PATTERN\_DYADIC\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1RateControlFlagBitsKHR.html)
- If `flags` contains [VK\_VIDEO\_ENCODE\_AV1\_RATE\_CONTROL\_REGULAR\_GOP\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1RateControlFlagBitsKHR.html), then `gopFrameCount` **must** be greater than `0`
- If `keyFramePeriod` is not `0`, then it **must** be greater than or equal to `gopFrameCount`
- If `consecutiveBipredictiveFrameCount` is not `0`, then it **must** be less than `gopFrameCount`
- `temporalLayerCount` **must** be less than or equal to [VkVideoEncodeAV1CapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1CapabilitiesKHR.html)::`maxTemporalLayerCount`, as returned by [vkGetPhysicalDeviceVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoCapabilitiesKHR.html) for the used video profile

## See Also

[VK\_KHR\_video\_encode\_av1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_av1.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkVideoEncodeAV1RateControlFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1RateControlFlagsKHR.html)
