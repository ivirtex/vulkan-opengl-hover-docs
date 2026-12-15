[**VK_QCOM_filter_cubic_weights**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_filter_cubic_weights.html) — device extension

## Description

This extension extends cubic filtering by adding the ability to select a set of weights. Without this extension, the weights used in cubic filtering are limited to those corresponding to a Catmull-Rom spline. This extension adds support for 3 additional spline weights.

This extension adds a new structure that **can** be added to the `pNext` chain of [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html) that **can** be used to specify which set of cubic weights are used in cubic filtering. A similar structure can be added to the `pNext` chain of [VkBlitImageInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlitImageInfo2.html) to specify cubic weights used in a blit operation.

With this extension weights corresponding to the following additional splines can be selected for cubic filtered sampling and blits:

- Zero Tangent Cardinal
- B-Spline
- Mitchell-Netravali

## New Structures

- Extending [VkBlitImageInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlitImageInfo2.html):

  - [VkBlitImageCubicWeightsInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlitImageCubicWeightsInfoQCOM.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceCubicWeightsFeaturesQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceCubicWeightsFeaturesQCOM.html)
- Extending [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html):

  - [VkSamplerCubicWeightsCreateInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCubicWeightsCreateInfoQCOM.html)

## New Enums

- [VkCubicFilterWeightsQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkCubicFilterWeightsQCOM.html)

## New Enum Constants

- `VK_QCOM_FILTER_CUBIC_WEIGHTS_EXTENSION_NAME`
- `VK_QCOM_FILTER_CUBIC_WEIGHTS_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_BLIT\_IMAGE\_CUBIC\_WEIGHTS\_INFO\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_CUBIC\_WEIGHTS\_FEATURES\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SAMPLER\_CUBIC\_WEIGHTS\_CREATE\_INFO\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
