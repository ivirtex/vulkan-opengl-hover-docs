[**VK_NV_video_encode_rate_limited_quantization_map**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_video_encode_rate_limited_quantization_map.html) — device extension

## Description

This extension builds upon the `VK_KHR_video_encode_quantization_map` extension by enabling the application to mark a [quantization delta map](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-quantization-delta-map) as [rate-limited](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-rate-limited-quantization-delta-map).

The delta values of a quantization delta map are added to the quantization parameter values determined by rate control, and the result is clamped only to the minimum and maximum values of the applied rate control layer and of the video profile. This is what an application needs when the delta values express its requirements, for example for regions of interest. When the delta values are the result of an analysis of the picture content, such as adaptive quantization performed by the application, they are guidance relative to the decisions of rate control, and applying them exactly can move the size of the encoded picture away from the size that rate control chose. For example, a large negative delta value applied when rate control has already raised the quantization parameter values to the top of their range spends bits that rate control cannot recover, so the encoded bitstream exceeds the configured bitrate, and a map whose negative and positive delta values are designed to balance each other no longer does so when only the delta values of one sign are limited.

A rate-limited quantization delta map allows the implementation to attenuate a delta value of either sign toward zero, as far as its rate control algorithm requires. The implementation never reverses or exceeds a delta value, and the order of the resulting quantization parameter values across delta values is preserved. Implementations report per video profile the signs of the delta values that they limit; delta values of other signs, and all delta values when rate control is disabled, are applied as for any other quantization delta map.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceVideoEncodeRateLimitedQuantizationMapFeaturesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVideoEncodeRateLimitedQuantizationMapFeaturesNV.html)
- Extending [VkVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCapabilitiesKHR.html):

  - [VkVideoEncodeRateLimitedQuantizationMapCapabilitiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRateLimitedQuantizationMapCapabilitiesNV.html)
- Extending [VkVideoEncodeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeInfoKHR.html):

  - [VkVideoEncodeRateLimitedQuantizationMapInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRateLimitedQuantizationMapInfoNV.html)

## New Enums

- [VkVideoEncodeRateLimitedQuantizationMapFlagBitsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRateLimitedQuantizationMapFlagBitsNV.html)

## New Bitmasks

- [VkVideoEncodeRateLimitedQuantizationMapFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRateLimitedQuantizationMapFlagsNV.html)

## New Enum Constants

- `VK_NV_VIDEO_ENCODE_RATE_LIMITED_QUANTIZATION_MAP_EXTENSION_NAME`
- `VK_NV_VIDEO_ENCODE_RATE_LIMITED_QUANTIZATION_MAP_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_VIDEO\_ENCODE\_RATE\_LIMITED\_QUANTIZATION\_MAP\_FEATURES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_ENCODE\_RATE\_LIMITED\_QUANTIZATION\_MAP\_CAPABILITIES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_ENCODE\_RATE\_LIMITED\_QUANTIZATION\_MAP\_INFO\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
