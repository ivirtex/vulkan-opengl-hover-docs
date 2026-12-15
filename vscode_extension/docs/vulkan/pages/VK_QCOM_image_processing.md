[**VK_QCOM_image_processing**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_image_processing.html) — device extension

## Description

GPUs are commonly used to process images for various applications from 3D graphics to UI and from composition to compute applications. Simple scaling and filtering can be done with bilinear filtering, which comes for free during texture sampling. However, as screen sizes get larger and more use cases rely on GPU such as camera and video post-processing needs, there is increasing demand for GPU to support higher order filtering and other advanced image processing.

This extension introduces a new set of SPIR-V built-in functions for image processing. It exposes the following new imaging operations

- The `OpImageSampleWeightedQCOM` instruction takes 3 operands: *sampled image*, *weight image*, and texture coordinates. The instruction computes a weighted average of an MxN region of texels in the *sampled image*, using a set of MxN weights in the *weight image*.
- The `OpImageBoxFilterQCOM` instruction takes 3 operands: *sampled image*, *box size*, and texture coordinates. Note that *box size* specifies a floating-point width and height in texels. The instruction computes a weighted average of all texels in the *sampled image* that are covered (either partially or fully) by a box with the specified size and centered at the specified texture coordinates.
- The `OpImageBlockMatchSADQCOM` and `OpImageBlockMatchSSDQCOM` instructions each takes 5 operands: *target image*, *target coordinates*, *reference image*, *reference coordinates*, and *block size*. Each instruction computes an error metric, that describes whether a block of texels in the *target image* matches a corresponding block of texels in the *reference image*. The error metric is computed per-component. `OpImageBlockMatchSADQCOM` computes “Sum Of Absolute Difference” and `OpImageBlockMatchSSDQCOM` computes “Sum of Squared Difference”.

Each of the image processing instructions operate only on 2D images. The instructions do not-support sampling of mipmap, multi-plane, multi-layer, multi-sampled, or depth/stencil images. The instructions can be used in any shader stage.

Implementations of this extension should support these operations natively at the HW instruction level, offering potential performance gains as well as ease of development.

## New Structures

- Extending [VkImageViewCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateInfo.html):

  - [VkImageViewSampleWeightCreateInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewSampleWeightCreateInfoQCOM.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceImageProcessingFeaturesQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageProcessingFeaturesQCOM.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceImageProcessingPropertiesQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageProcessingPropertiesQCOM.html)

## New Enum Constants

- `VK_QCOM_IMAGE_PROCESSING_EXTENSION_NAME`
- `VK_QCOM_IMAGE_PROCESSING_SPEC_VERSION`
- Extending [VkDescriptorType](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html):

  - [VK\_DESCRIPTOR\_TYPE\_BLOCK\_MATCH\_IMAGE\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html)
  - [VK\_DESCRIPTOR\_TYPE\_SAMPLE\_WEIGHT\_IMAGE\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html)
- Extending [VkImageUsageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html):

  - [VK\_IMAGE\_USAGE\_SAMPLE\_BLOCK\_MATCH\_BIT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html)
  - [VK\_IMAGE\_USAGE\_SAMPLE\_WEIGHT\_BIT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html)
- Extending [VkSamplerCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateFlagBits.html):

  - [VK\_SAMPLER\_CREATE\_IMAGE\_PROCESSING\_BIT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateFlagBits.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_IMAGE\_VIEW\_SAMPLE\_WEIGHT\_CREATE\_INFO\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_IMAGE\_PROCESSING\_FEATURES\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_IMAGE\_PROCESSING\_PROPERTIES\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

If [VK\_KHR\_format\_feature\_flags2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_format_feature_flags2.html) or [Vulkan Version 1.3](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.3) is supported:

- Extending [VkFormatFeatureFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2.html):

  - [VK\_FORMAT\_FEATURE\_2\_BLOCK\_MATCHING\_BIT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2KHR.html)
  - [VK\_FORMAT\_FEATURE\_2\_BOX\_FILTER\_SAMPLED\_BIT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2KHR.html)
  - [VK\_FORMAT\_FEATURE\_2\_WEIGHT\_IMAGE\_BIT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2KHR.html)
  - [VK\_FORMAT\_FEATURE\_2\_WEIGHT\_SAMPLED\_IMAGE\_BIT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2KHR.html)
