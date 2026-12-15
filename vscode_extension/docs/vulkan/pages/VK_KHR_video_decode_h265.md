[**VK_KHR_video_decode_h265**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_decode_h265.html) — device extension

## Description

This extension builds upon the `VK_KHR_video_decode_queue` extension by adding support for decoding elementary video stream sequences compliant with the H.265/HEVC video compression standard.

> This extension was promoted to `KHR` from the provisional extension `VK_EXT_video_decode_h265`.

## New Structures

- Extending [VkVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCapabilitiesKHR.html):

  - [VkVideoDecodeH265CapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeH265CapabilitiesKHR.html)
- Extending [VkVideoDecodeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeInfoKHR.html):

  - [VkVideoDecodeH265PictureInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeH265PictureInfoKHR.html)
- Extending [VkVideoProfileInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoProfileInfoKHR.html), [VkQueryPoolCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolCreateInfo.html):

  - [VkVideoDecodeH265ProfileInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeH265ProfileInfoKHR.html)
- Extending [VkVideoReferenceSlotInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoReferenceSlotInfoKHR.html):

  - [VkVideoDecodeH265DpbSlotInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeH265DpbSlotInfoKHR.html)
- Extending [VkVideoSessionParametersCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionParametersCreateInfoKHR.html):

  - [VkVideoDecodeH265SessionParametersCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeH265SessionParametersCreateInfoKHR.html)
- Extending [VkVideoSessionParametersUpdateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionParametersUpdateInfoKHR.html):

  - [VkVideoDecodeH265SessionParametersAddInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeH265SessionParametersAddInfoKHR.html)

## New Enum Constants

- `VK_KHR_VIDEO_DECODE_H265_EXTENSION_NAME`
- `VK_KHR_VIDEO_DECODE_H265_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_VIDEO\_DECODE\_H265\_CAPABILITIES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_DECODE\_H265\_DPB\_SLOT\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_DECODE\_H265\_PICTURE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_DECODE\_H265\_PROFILE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_DECODE\_H265\_SESSION\_PARAMETERS\_ADD\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_DECODE\_H265\_SESSION\_PARAMETERS\_CREATE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
- Extending [VkVideoCodecOperationFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodecOperationFlagBitsKHR.html):

  - [VK\_VIDEO\_CODEC\_OPERATION\_DECODE\_H265\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodecOperationFlagBitsKHR.html)
