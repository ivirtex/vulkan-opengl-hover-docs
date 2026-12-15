[**VK_NV_video_encode_downsampled_pictures**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_video_encode_downsampled_pictures.html) — device extension

## Description

This extension builds upon the `VK_KHR_video_encode_queue` extension by enabling the application to specify [downsampled pictures](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-downsampled-picture) to video encode operations: versions of the encode input picture whose resolution is reduced by one or more downsample factors (2x2, 4x4, 8x8, or 16x16). Implementations **may** use these pictures to guide their encoding decisions, for example in analysis stages that work on reduced-resolution pictures, such as look-ahead, adaptive quantization, or hierarchical motion estimation, whose results guide rate control and motion search; different analysis stages **may** use different downsample factors.

Support for downsampled pictures and the supported downsample factors are reported per video profile, and implementations report per video encode quality level whether they recommend specifying them and which downsample factors their analysis uses. A video session declares its downsample factors when it is created, and each video encode operation either specifies a downsampled encode input picture for every one of them or specifies none. Each video encode operation declares the class of the filter used to produce the downsampled pictures. Downsampled versions of the reference pictures are kept by the implementation itself, in storage that each image subresource of a DPB image created with a [VkVideoEncodeDownsampledPictureImageCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledPictureImageCreateInfoNV.html) structure provides for the downsample factors specified when the image is created. However many internal stages the implementation uses for its analysis, the application records and synchronizes one video encode operation per encoded picture. Specifying downsampled pictures is never required, the implementation **may** ignore them, and specifying or omitting them does not affect whether the encoded bitstream is compliant or the rate control state, and never activates, deactivates, or invalidates a DPB slot. Every reference picture of a video encode operation has to have been reconstructed with the same use of downsampled pictures, so an application typically starts or stops specifying them at a video encode operation that uses no reference pictures, such as one that encodes an IDR picture starting a closed group of pictures.

## New Structures

- Extending [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html), [VkPhysicalDeviceImageFormatInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageFormatInfo2.html):

  - [VkVideoEncodeDownsampledPictureImageCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledPictureImageCreateInfoNV.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceVideoEncodeDownsampledPicturesFeaturesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVideoEncodeDownsampledPicturesFeaturesNV.html)
- Extending [VkVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCapabilitiesKHR.html):

  - [VkVideoEncodeDownsampledPicturesCapabilitiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledPicturesCapabilitiesNV.html)
- Extending [VkVideoEncodeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeInfoKHR.html):

  - [VkVideoEncodeDownsampledPicturesInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledPicturesInfoNV.html)
- Extending [VkVideoEncodeQualityLevelPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeQualityLevelPropertiesKHR.html):

  - [VkVideoEncodeQualityLevelDownsampledPicturesPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeQualityLevelDownsampledPicturesPropertiesNV.html)
- Extending [VkVideoSessionCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateInfoKHR.html):

  - [VkVideoEncodeDownsampledPicturesSessionCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledPicturesSessionCreateInfoNV.html)

## New Enums

- [VkVideoEncodeDownsampleFactorFlagBitsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampleFactorFlagBitsNV.html)
- [VkVideoEncodeDownsampledPictureComponentFlagBitsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledPictureComponentFlagBitsNV.html)
- [VkVideoEncodeDownsampledPicturesCapabilityFlagBitsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledPicturesCapabilityFlagBitsNV.html)
- [VkVideoEncodeDownsampledReferenceSourceFlagBitsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledReferenceSourceFlagBitsNV.html)
- [VkVideoEncodeDownsamplingFilterClassNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsamplingFilterClassNV.html)

## New Bitmasks

- [VkVideoEncodeDownsampleFactorFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampleFactorFlagsNV.html)
- [VkVideoEncodeDownsampledPictureComponentFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledPictureComponentFlagsNV.html)
- [VkVideoEncodeDownsampledPicturesCapabilityFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledPicturesCapabilityFlagsNV.html)
- [VkVideoEncodeDownsampledReferenceSourceFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledReferenceSourceFlagsNV.html)

## New Enum Constants

- `VK_NV_VIDEO_ENCODE_DOWNSAMPLED_PICTURES_EXTENSION_NAME`
- `VK_NV_VIDEO_ENCODE_DOWNSAMPLED_PICTURES_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_VIDEO\_ENCODE\_DOWNSAMPLED\_PICTURES\_FEATURES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_ENCODE\_DOWNSAMPLED\_PICTURES\_CAPABILITIES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_ENCODE\_DOWNSAMPLED\_PICTURES\_INFO\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_ENCODE\_DOWNSAMPLED\_PICTURES\_SESSION\_CREATE\_INFO\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_ENCODE\_DOWNSAMPLED\_PICTURE\_IMAGE\_CREATE\_INFO\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_ENCODE\_QUALITY\_LEVEL\_DOWNSAMPLED\_PICTURES\_PROPERTIES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
- Extending [VkVideoSessionCreateFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateFlagBitsKHR.html):

  - [VK\_VIDEO\_SESSION\_CREATE\_ALLOW\_ENCODE\_DOWNSAMPLED\_PICTURES\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateFlagBitsKHR.html)
