[**VK_QCOM_image_processing3**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_image_processing3.html) — device extension

## Description

This extension introduces a new SPIR-V built-in function to support predefined image gather operations used in popular image processing algorithms such as super resolution upscaling and contrast-adaptive sharpening.

The `OpImageGatherQCOM` instruction supports the following modes:

- `GatherH2QCOM` - produces an image gather with an extra horizontal offset
- `GatherV2QCOM` - produces an image gather with an extra vertical offset. Combined with `OpImageGather` and `GatherH2QCOM`, this is useful for creating a 12-tap filter for upscaling.
- `GatherDQCOM` - produces an image gather by sampling the cardinal offsets. Combined with a point sample of the center texel, this is useful for creating a 5-tap sharpening filter (eg. CAS).
- `Gather4x1QCOM` - produces an image gather by sampling 4 texels in a horizontal row. This is useful for kernels requiring vectorized loads, and can help with cache locality for linear access.

Each of the image processing instructions operate on the same sampled images that the `OpImage*Gather` instructions support with the exception of cube-maps, depth comparison, `ConstOffsets`, and sparse residency check.

Implementations of this extension should support these operations natively at the HW instruction level, offering potential performance gains as well as ease of development.

This extension also adds some block matching improvements over `VK_QCOM_image_processing` and `VK_QCOM_image_processing2` by exposing more formats and wrap modes.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceImageProcessing3FeaturesQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageProcessing3FeaturesQCOM.html)

## New Enum Constants

- `VK_QCOM_IMAGE_PROCESSING_3_EXTENSION_NAME`
- `VK_QCOM_IMAGE_PROCESSING_3_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_IMAGE\_PROCESSING\_3\_FEATURES\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

If [VK\_QCOM\_image\_processing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_image_processing.html) is supported:

- Extending [VkFormatFeatureFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2.html):

  - [VK\_FORMAT\_FEATURE\_2\_BLOCK\_MATCHING\_SXD\_BIT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2KHR.html)

## New SPIR-V Capabilities

- [ImageGatherLinearQCOM](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-ImageGatherLinearQCOM)
- [ImageGatherExtendedModesQCOM](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-ImageGatherExtendedModesQCOM)
