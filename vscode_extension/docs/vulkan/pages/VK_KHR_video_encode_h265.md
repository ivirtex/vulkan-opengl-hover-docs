[**VK_KHR_video_encode_h265**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_h265.html) — device extension

## Description

This extension builds upon the `VK_KHR_video_encode_queue` extension by adding support for encoding elementary video stream sequences compliant with the H.265/HEVC video compression standard.

> This extension was promoted to `KHR` from the provisional extension `VK_EXT_video_encode_h265`.

## New Structures

- [VkVideoEncodeH265FrameSizeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265FrameSizeKHR.html)
- [VkVideoEncodeH265NaluSliceSegmentInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265NaluSliceSegmentInfoKHR.html)
- [VkVideoEncodeH265QpKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265QpKHR.html)
- Extending [VkVideoBeginCodingInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoBeginCodingInfoKHR.html):

  - [VkVideoEncodeH265GopRemainingFrameInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265GopRemainingFrameInfoKHR.html)
- Extending [VkVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCapabilitiesKHR.html):

  - [VkVideoEncodeH265CapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265CapabilitiesKHR.html)
- Extending [VkVideoCodingControlInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodingControlInfoKHR.html), [VkVideoBeginCodingInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoBeginCodingInfoKHR.html):

  - [VkVideoEncodeH265RateControlInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265RateControlInfoKHR.html)
- Extending [VkVideoEncodeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeInfoKHR.html):

  - [VkVideoEncodeH265PictureInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265PictureInfoKHR.html)
- Extending [VkVideoEncodeQualityLevelPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeQualityLevelPropertiesKHR.html):

  - [VkVideoEncodeH265QualityLevelPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265QualityLevelPropertiesKHR.html)
- Extending [VkVideoEncodeRateControlLayerInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRateControlLayerInfoKHR.html):

  - [VkVideoEncodeH265RateControlLayerInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265RateControlLayerInfoKHR.html)
- Extending [VkVideoEncodeSessionParametersFeedbackInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeSessionParametersFeedbackInfoKHR.html):

  - [VkVideoEncodeH265SessionParametersFeedbackInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265SessionParametersFeedbackInfoKHR.html)
- Extending [VkVideoEncodeSessionParametersGetInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeSessionParametersGetInfoKHR.html):

  - [VkVideoEncodeH265SessionParametersGetInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265SessionParametersGetInfoKHR.html)
- Extending [VkVideoProfileInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoProfileInfoKHR.html), [VkQueryPoolCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolCreateInfo.html):

  - [VkVideoEncodeH265ProfileInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265ProfileInfoKHR.html)
- Extending [VkVideoReferenceSlotInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoReferenceSlotInfoKHR.html):

  - [VkVideoEncodeH265DpbSlotInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265DpbSlotInfoKHR.html)
- Extending [VkVideoSessionCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateInfoKHR.html):

  - [VkVideoEncodeH265SessionCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265SessionCreateInfoKHR.html)
- Extending [VkVideoSessionParametersCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionParametersCreateInfoKHR.html):

  - [VkVideoEncodeH265SessionParametersCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265SessionParametersCreateInfoKHR.html)
- Extending [VkVideoSessionParametersUpdateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionParametersUpdateInfoKHR.html):

  - [VkVideoEncodeH265SessionParametersAddInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265SessionParametersAddInfoKHR.html)

## New Enums

- [VkVideoEncodeH265CapabilityFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265CapabilityFlagBitsKHR.html)
- [VkVideoEncodeH265CtbSizeFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265CtbSizeFlagBitsKHR.html)
- [VkVideoEncodeH265RateControlFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265RateControlFlagBitsKHR.html)
- [VkVideoEncodeH265StdFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265StdFlagBitsKHR.html)
- [VkVideoEncodeH265TransformBlockSizeFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265TransformBlockSizeFlagBitsKHR.html)

## New Bitmasks

- [VkVideoEncodeH265CapabilityFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265CapabilityFlagsKHR.html)
- [VkVideoEncodeH265CtbSizeFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265CtbSizeFlagsKHR.html)
- [VkVideoEncodeH265RateControlFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265RateControlFlagsKHR.html)
- [VkVideoEncodeH265StdFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265StdFlagsKHR.html)
- [VkVideoEncodeH265TransformBlockSizeFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265TransformBlockSizeFlagsKHR.html)

## New Enum Constants

- `VK_KHR_VIDEO_ENCODE_H265_EXTENSION_NAME`
- `VK_KHR_VIDEO_ENCODE_H265_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_VIDEO\_ENCODE\_H265\_CAPABILITIES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_ENCODE\_H265\_DPB\_SLOT\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_ENCODE\_H265\_GOP\_REMAINING\_FRAME\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_ENCODE\_H265\_NALU\_SLICE\_SEGMENT\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_ENCODE\_H265\_PICTURE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_ENCODE\_H265\_PROFILE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_ENCODE\_H265\_QUALITY\_LEVEL\_PROPERTIES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_ENCODE\_H265\_RATE\_CONTROL\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_ENCODE\_H265\_RATE\_CONTROL\_LAYER\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_ENCODE\_H265\_SESSION\_CREATE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_ENCODE\_H265\_SESSION\_PARAMETERS\_ADD\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_ENCODE\_H265\_SESSION\_PARAMETERS\_CREATE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_ENCODE\_H265\_SESSION\_PARAMETERS\_FEEDBACK\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_ENCODE\_H265\_SESSION\_PARAMETERS\_GET\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
- Extending [VkVideoCodecOperationFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodecOperationFlagBitsKHR.html):

  - [VK\_VIDEO\_CODEC\_OPERATION\_ENCODE\_H265\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodecOperationFlagBitsKHR.html)
