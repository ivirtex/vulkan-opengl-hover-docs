[**VK_KHR_video_encode_queue**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_queue.html) — device extension

## Description

This extension builds upon the `VK_KHR_video_queue` extension by adding common APIs specific to video encoding and thus enabling implementations to expose queue families supporting video encode operations.

More specifically, it adds video encode specific capabilities and a new command buffer command that allows recording video encode operations against a video session.

This extension is to be used in conjunction with other codec specific video encode extensions that enable encoding video sequences of specific video compression standards.

## New Commands

- [vkCmdEncodeVideoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEncodeVideoKHR.html)
- [vkGetEncodedVideoSessionParametersKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetEncodedVideoSessionParametersKHR.html)
- [vkGetPhysicalDeviceVideoEncodeQualityLevelPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoEncodeQualityLevelPropertiesKHR.html)

## New Structures

- [VkPhysicalDeviceVideoEncodeQualityLevelInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVideoEncodeQualityLevelInfoKHR.html)
- [VkVideoEncodeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeInfoKHR.html)
- [VkVideoEncodeQualityLevelPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeQualityLevelPropertiesKHR.html)
- [VkVideoEncodeRateControlLayerInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRateControlLayerInfoKHR.html)
- [VkVideoEncodeSessionParametersFeedbackInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeSessionParametersFeedbackInfoKHR.html)
- [VkVideoEncodeSessionParametersGetInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeSessionParametersGetInfoKHR.html)
- Extending [VkQueryPoolCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolCreateInfo.html):

  - [VkQueryPoolVideoEncodeFeedbackCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolVideoEncodeFeedbackCreateInfoKHR.html)
- Extending [VkVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCapabilitiesKHR.html):

  - [VkVideoEncodeCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeCapabilitiesKHR.html)
- Extending [VkVideoCodingControlInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodingControlInfoKHR.html), [VkVideoBeginCodingInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoBeginCodingInfoKHR.html):

  - [VkVideoEncodeRateControlInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRateControlInfoKHR.html)
- Extending [VkVideoCodingControlInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodingControlInfoKHR.html), [VkVideoSessionParametersCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionParametersCreateInfoKHR.html):

  - [VkVideoEncodeQualityLevelInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeQualityLevelInfoKHR.html)
- Extending [VkVideoProfileInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoProfileInfoKHR.html), [VkQueryPoolCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolCreateInfo.html):

  - [VkVideoEncodeUsageInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeUsageInfoKHR.html)

## New Enums

- [VkVideoEncodeCapabilityFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeCapabilityFlagBitsKHR.html)
- [VkVideoEncodeContentFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeContentFlagBitsKHR.html)
- [VkVideoEncodeFeedbackFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html)
- [VkVideoEncodeRateControlModeFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRateControlModeFlagBitsKHR.html)
- [VkVideoEncodeTuningModeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeTuningModeKHR.html)
- [VkVideoEncodeUsageFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeUsageFlagBitsKHR.html)

## New Bitmasks

- [VkVideoEncodeCapabilityFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeCapabilityFlagsKHR.html)
- [VkVideoEncodeContentFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeContentFlagsKHR.html)
- [VkVideoEncodeFeedbackFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagsKHR.html)
- [VkVideoEncodeFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFlagsKHR.html)
- [VkVideoEncodeRateControlFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRateControlFlagsKHR.html)
- [VkVideoEncodeRateControlModeFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRateControlModeFlagsKHR.html)
- [VkVideoEncodeUsageFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeUsageFlagsKHR.html)

## New Enum Constants

- `VK_KHR_VIDEO_ENCODE_QUEUE_EXTENSION_NAME`
- `VK_KHR_VIDEO_ENCODE_QUEUE_SPEC_VERSION`
- Extending [VkAccessFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2.html):

  - [VK\_ACCESS\_2\_VIDEO\_ENCODE\_READ\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
  - [VK\_ACCESS\_2\_VIDEO\_ENCODE\_WRITE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
- Extending [VkBufferUsageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html):

  - [VK\_BUFFER\_USAGE\_VIDEO\_ENCODE\_DST\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html)
  - [VK\_BUFFER\_USAGE\_VIDEO\_ENCODE\_SRC\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html)
- Extending [VkFormatFeatureFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html):

  - [VK\_FORMAT\_FEATURE\_VIDEO\_ENCODE\_DPB\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)
  - [VK\_FORMAT\_FEATURE\_VIDEO\_ENCODE\_INPUT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)
- Extending [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html):

  - [VK\_IMAGE\_LAYOUT\_VIDEO\_ENCODE\_DPB\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
  - [VK\_IMAGE\_LAYOUT\_VIDEO\_ENCODE\_DST\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
  - [VK\_IMAGE\_LAYOUT\_VIDEO\_ENCODE\_SRC\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
- Extending [VkImageUsageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html):

  - [VK\_IMAGE\_USAGE\_VIDEO\_ENCODE\_DPB\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html)
  - [VK\_IMAGE\_USAGE\_VIDEO\_ENCODE\_DST\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html)
  - [VK\_IMAGE\_USAGE\_VIDEO\_ENCODE\_SRC\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html)
- Extending [VkPipelineStageFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2.html):

  - [VK\_PIPELINE\_STAGE\_2\_VIDEO\_ENCODE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)
- Extending [VkQueryResultStatusKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultStatusKHR.html):

  - [VK\_QUERY\_RESULT\_STATUS\_INSUFFICIENT\_BITSTREAM\_BUFFER\_RANGE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultStatusKHR.html)
- Extending [VkQueryType](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html):

  - [VK\_QUERY\_TYPE\_VIDEO\_ENCODE\_FEEDBACK\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html)
- Extending [VkQueueFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html):

  - [VK\_QUEUE\_VIDEO\_ENCODE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html)
- Extending [VkResult](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html):

  - [VK\_ERROR\_INVALID\_VIDEO\_STD\_PARAMETERS\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_VIDEO\_ENCODE\_QUALITY\_LEVEL\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_QUERY\_POOL\_VIDEO\_ENCODE\_FEEDBACK\_CREATE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_ENCODE\_CAPABILITIES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_ENCODE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_ENCODE\_QUALITY\_LEVEL\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_ENCODE\_QUALITY\_LEVEL\_PROPERTIES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_ENCODE\_RATE\_CONTROL\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_ENCODE\_RATE\_CONTROL\_LAYER\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_ENCODE\_SESSION\_PARAMETERS\_FEEDBACK\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_ENCODE\_SESSION\_PARAMETERS\_GET\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_ENCODE\_USAGE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
- Extending [VkVideoCodingControlFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodingControlFlagBitsKHR.html):

  - [VK\_VIDEO\_CODING\_CONTROL\_ENCODE\_QUALITY\_LEVEL\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodingControlFlagBitsKHR.html)
  - [VK\_VIDEO\_CODING\_CONTROL\_ENCODE\_RATE\_CONTROL\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodingControlFlagBitsKHR.html)
- Extending [VkVideoSessionCreateFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateFlagBitsKHR.html):

  - [VK\_VIDEO\_SESSION\_CREATE\_ALLOW\_ENCODE\_PARAMETER\_OPTIMIZATIONS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateFlagBitsKHR.html)

If [VK\_KHR\_format\_feature\_flags2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_format_feature_flags2.html) or [Vulkan Version 1.3](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.3) is supported:

- Extending [VkFormatFeatureFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2.html):

  - [VK\_FORMAT\_FEATURE\_2\_VIDEO\_ENCODE\_DPB\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2KHR.html)
  - [VK\_FORMAT\_FEATURE\_2\_VIDEO\_ENCODE\_INPUT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2KHR.html)
