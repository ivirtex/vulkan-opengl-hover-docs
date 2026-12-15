[**VkVideoEncodeAV1CapabilityFlagBitsKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1CapabilityFlagBitsKHR.html) — AV1 encode capability flags

Bits which **may** be set in [VkVideoEncodeAV1CapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1CapabilitiesKHR.html)::`flags`, indicating the AV1 encoding capabilities supported, are:

```c
// Provided by VK_KHR_video_encode_av1
typedef enum VkVideoEncodeAV1CapabilityFlagBitsKHR {
    VK_VIDEO_ENCODE_AV1_CAPABILITY_PER_RATE_CONTROL_GROUP_MIN_MAX_Q_INDEX_BIT_KHR = 0x00000001,
    VK_VIDEO_ENCODE_AV1_CAPABILITY_GENERATE_OBU_EXTENSION_HEADER_BIT_KHR = 0x00000002,
    VK_VIDEO_ENCODE_AV1_CAPABILITY_PRIMARY_REFERENCE_CDF_ONLY_BIT_KHR = 0x00000004,
    VK_VIDEO_ENCODE_AV1_CAPABILITY_FRAME_SIZE_OVERRIDE_BIT_KHR = 0x00000008,
    VK_VIDEO_ENCODE_AV1_CAPABILITY_MOTION_VECTOR_SCALING_BIT_KHR = 0x00000010,
  // Provided by VK_KHR_video_encode_av1 with VK_KHR_video_encode_intra_refresh
    VK_VIDEO_ENCODE_AV1_CAPABILITY_COMPOUND_PREDICTION_INTRA_REFRESH_BIT_KHR = 0x00000020,
} VkVideoEncodeAV1CapabilityFlagBitsKHR;
```

## Description

- [VK\_VIDEO\_ENCODE\_AV1\_CAPABILITY\_PER\_RATE\_CONTROL\_GROUP\_MIN\_MAX\_Q\_INDEX\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1CapabilityFlagBitsKHR.html) specifies support for specifying different quantizer index values in the members of [VkVideoEncodeAV1QIndexKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1QIndexKHR.html).
- [VK\_VIDEO\_ENCODE\_AV1\_CAPABILITY\_GENERATE\_OBU\_EXTENSION\_HEADER\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1CapabilityFlagBitsKHR.html) specifies support for generating OBU extension headers, as defined in section 5.3.3 of the [AV1 Specification](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#aomedia-av1).
- [VK\_VIDEO\_ENCODE\_AV1\_CAPABILITY\_PRIMARY\_REFERENCE\_CDF\_ONLY\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1CapabilityFlagBitsKHR.html) specifies support for using the primary reference frame indicated by the value of `StdVideoEncodeAV1PictureInfo`::`primary_ref_frame` in the [AV1 picture information](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-picture-info) only for CDF data reference, as defined in section 6.8.2 of the [AV1 Specification](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#aomedia-av1).
- [VK\_VIDEO\_ENCODE\_AV1\_CAPABILITY\_FRAME\_SIZE\_OVERRIDE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1CapabilityFlagBitsKHR.html) specifies support for encoding a picture with a frame size different from the maximum frame size defined in the [active AV1 sequence header](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-active-sequence-header). If this capability is not supported, then `frame_size_override_flag` **must** not be set in the [AV1 picture information](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-picture-info) of the encoded frame and the coded extent of the [encode input picture](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-input-picture) **must** match the maximum coded extent allowed by the [active AV1 sequence header](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-active-sequence-header), i.e. (`max_frame_width_minus_1` + 1, `max_frame_height_minus_1` + 1).
- [VK\_VIDEO\_ENCODE\_AV1\_CAPABILITY\_MOTION\_VECTOR\_SCALING\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1CapabilityFlagBitsKHR.html) specifies support for motion vector scaling, as defined in section 7.11.3.3 of the [AV1 Specification](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#aomedia-av1). If this capability is not supported, then the coded extent of all [active reference pictures](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#active-reference-pictures) **must** match the coded extent of the [encode input picture](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-input-picture). This capability **may** only be supported by a video profile when [VK\_VIDEO\_ENCODE\_AV1\_CAPABILITY\_FRAME\_SIZE\_OVERRIDE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1CapabilityFlagBitsKHR.html) is also supported.
- [VK\_VIDEO\_ENCODE\_AV1\_CAPABILITY\_COMPOUND\_PREDICTION\_INTRA\_REFRESH\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1CapabilityFlagBitsKHR.html) specifies support for encoding frames using [unidirectional or bidirectional compound prediction mode](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-prediction-modes) with [intra refresh](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-intra-refresh) enabled.

## See Also

[VK\_KHR\_video\_encode\_av1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_av1.html), [VkVideoEncodeAV1CapabilityFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1CapabilityFlagsKHR.html)
