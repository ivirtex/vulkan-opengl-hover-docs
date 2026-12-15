[**VK_KHR_video_decode_av1**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_decode_av1.html) — device extension

## Description

This extension builds upon the `VK_KHR_video_decode_queue` extension by adding support for decoding elementary video stream sequences compliant with the AV1 video compression standard.

## New Structures

- Extending [VkVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCapabilitiesKHR.html):

  - [VkVideoDecodeAV1CapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeAV1CapabilitiesKHR.html)
- Extending [VkVideoDecodeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeInfoKHR.html):

  - [VkVideoDecodeAV1PictureInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeAV1PictureInfoKHR.html)
- Extending [VkVideoProfileInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoProfileInfoKHR.html), [VkQueryPoolCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolCreateInfo.html):

  - [VkVideoDecodeAV1ProfileInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeAV1ProfileInfoKHR.html)
- Extending [VkVideoReferenceSlotInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoReferenceSlotInfoKHR.html):

  - [VkVideoDecodeAV1DpbSlotInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeAV1DpbSlotInfoKHR.html)
- Extending [VkVideoSessionParametersCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionParametersCreateInfoKHR.html):

  - [VkVideoDecodeAV1SessionParametersCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeAV1SessionParametersCreateInfoKHR.html)

## New Enum Constants

- `VK_KHR_VIDEO_DECODE_AV1_EXTENSION_NAME`
- `VK_KHR_VIDEO_DECODE_AV1_SPEC_VERSION`
- [VK\_MAX\_VIDEO\_AV1\_REFERENCES\_PER\_FRAME\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAX_VIDEO_AV1_REFERENCES_PER_FRAME_KHR.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_VIDEO\_DECODE\_AV1\_CAPABILITIES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_DECODE\_AV1\_DPB\_SLOT\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_DECODE\_AV1\_PICTURE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_DECODE\_AV1\_PROFILE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_DECODE\_AV1\_SESSION\_PARAMETERS\_CREATE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
- Extending [VkVideoCodecOperationFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodecOperationFlagBitsKHR.html):

  - [VK\_VIDEO\_CODEC\_OPERATION\_DECODE\_AV1\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodecOperationFlagBitsKHR.html)
