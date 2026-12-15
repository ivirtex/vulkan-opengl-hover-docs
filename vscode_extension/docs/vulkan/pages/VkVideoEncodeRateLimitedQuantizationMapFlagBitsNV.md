[**VkVideoEncodeRateLimitedQuantizationMapFlagBitsNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRateLimitedQuantizationMapFlagBitsNV.html) — Signs of delta values that rate-limited quantization delta maps can limit

Bits which **can** be set in [VkVideoEncodeRateLimitedQuantizationMapCapabilitiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRateLimitedQuantizationMapCapabilitiesNV.html)::`rateLimitedDeltaFlags`, indicating the signs of the delta values that the implementation **may** limit in [rate-limited quantization delta maps](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-rate-limited-quantization-delta-map), are:

```c
// Provided by VK_NV_video_encode_rate_limited_quantization_map
typedef enum VkVideoEncodeRateLimitedQuantizationMapFlagBitsNV {
    VK_VIDEO_ENCODE_RATE_LIMITED_QUANTIZATION_MAP_LIMIT_NEGATIVE_DELTAS_BIT_NV = 0x00000001,
    VK_VIDEO_ENCODE_RATE_LIMITED_QUANTIZATION_MAP_LIMIT_POSITIVE_DELTAS_BIT_NV = 0x00000002,
} VkVideoEncodeRateLimitedQuantizationMapFlagBitsNV;
```

## Description

- [VK\_VIDEO\_ENCODE\_RATE\_LIMITED\_QUANTIZATION\_MAP\_LIMIT\_NEGATIVE\_DELTAS\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRateLimitedQuantizationMapFlagBitsNV.html) specifies that the implementation **may** attenuate negative delta values, which decrease quantization parameter values.
- [VK\_VIDEO\_ENCODE\_RATE\_LIMITED\_QUANTIZATION\_MAP\_LIMIT\_POSITIVE\_DELTAS\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRateLimitedQuantizationMapFlagBitsNV.html) specifies that the implementation **may** attenuate positive delta values, which increase quantization parameter values.

## See Also

[VK\_NV\_video\_encode\_rate\_limited\_quantization\_map](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_video_encode_rate_limited_quantization_map.html), [VkVideoEncodeRateLimitedQuantizationMapFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRateLimitedQuantizationMapFlagsNV.html)
