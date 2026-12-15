[**VkVideoEncodeH264RateControlFlagBitsKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264RateControlFlagBitsKHR.html) — H.264 encode rate control bits

Bits which **can** be set in [VkVideoEncodeH264RateControlInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264RateControlInfoKHR.html)::`flags`, specifying H.264 rate control flags, are:

```c
// Provided by VK_KHR_video_encode_h264
typedef enum VkVideoEncodeH264RateControlFlagBitsKHR {
    VK_VIDEO_ENCODE_H264_RATE_CONTROL_ATTEMPT_HRD_COMPLIANCE_BIT_KHR = 0x00000001,
    VK_VIDEO_ENCODE_H264_RATE_CONTROL_REGULAR_GOP_BIT_KHR = 0x00000002,
    VK_VIDEO_ENCODE_H264_RATE_CONTROL_REFERENCE_PATTERN_FLAT_BIT_KHR = 0x00000004,
    VK_VIDEO_ENCODE_H264_RATE_CONTROL_REFERENCE_PATTERN_DYADIC_BIT_KHR = 0x00000008,
    VK_VIDEO_ENCODE_H264_RATE_CONTROL_TEMPORAL_LAYER_PATTERN_DYADIC_BIT_KHR = 0x00000010,
} VkVideoEncodeH264RateControlFlagBitsKHR;
```

## Description

- [VK\_VIDEO\_ENCODE\_H264\_RATE\_CONTROL\_ATTEMPT\_HRD\_COMPLIANCE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264RateControlFlagBitsKHR.html) specifies that rate control **should** attempt to produce an HRD compliant bitstream, as defined in annex C of the [ITU-T H.264 Specification](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#itu-t-h264).
- [VK\_VIDEO\_ENCODE\_H264\_RATE\_CONTROL\_REGULAR\_GOP\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264RateControlFlagBitsKHR.html) specifies that the application intends to use a [regular GOP structure](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h264-regular-gop) according to the parameters specified in the `gopFrameCount`, `idrPeriod`, and `consecutiveBFrameCount` members of the [VkVideoEncodeH264RateControlInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264RateControlInfoKHR.html) structure.
- [VK\_VIDEO\_ENCODE\_H264\_RATE\_CONTROL\_REFERENCE\_PATTERN\_FLAT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264RateControlFlagBitsKHR.html) specifies that the application intends to follow a [flat reference pattern](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h264-ref-pattern-flat) in the GOP.
- [VK\_VIDEO\_ENCODE\_H264\_RATE\_CONTROL\_REFERENCE\_PATTERN\_DYADIC\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264RateControlFlagBitsKHR.html) specifies that the application intends to follow a [dyadic reference pattern](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h264-ref-pattern-dyadic) in the GOP.
- [VK\_VIDEO\_ENCODE\_H264\_RATE\_CONTROL\_TEMPORAL\_LAYER\_PATTERN\_DYADIC\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264RateControlFlagBitsKHR.html) specifies that the application intends to follow a [dyadic temporal layer pattern](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h264-layer-pattern-dyadic).

## See Also

[VK\_KHR\_video\_encode\_h264](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_h264.html), [VkVideoEncodeH264RateControlFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264RateControlFlagsKHR.html)
