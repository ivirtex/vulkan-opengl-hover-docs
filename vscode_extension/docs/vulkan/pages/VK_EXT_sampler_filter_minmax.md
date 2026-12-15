[**VK_EXT_sampler_filter_minmax**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_sampler_filter_minmax.html) — device extension

## Description

In unextended Vulkan, minification and magnification filters such as LINEAR allow sampled image lookups to return a filtered texel value produced by computing a weighted average of a collection of texels in the neighborhood of the texture coordinate provided.

This extension provides a new sampler parameter which allows applications to produce a filtered texel value by computing a component-wise minimum (MIN) or maximum (MAX) of the texels that would normally be averaged. The reduction mode is orthogonal to the minification and magnification filter parameters. The filter parameters are used to identify the set of texels used to produce a final filtered value; the reduction mode identifies how these texels are combined.

## Promotion to Vulkan 1.2

All functionality in this extension is included in core Vulkan 1.2, with the EXT suffix omitted. The original type, enum, and command names are still available as aliases of the core functionality.

## New Structures

- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceSamplerFilterMinmaxPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSamplerFilterMinmaxPropertiesEXT.html)
- Extending [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html):

  - [VkSamplerReductionModeCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerReductionModeCreateInfoEXT.html)

## New Enums

- [VkSamplerReductionModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerReductionModeEXT.html)

## New Enum Constants

- `VK_EXT_SAMPLER_FILTER_MINMAX_EXTENSION_NAME`
- `VK_EXT_SAMPLER_FILTER_MINMAX_SPEC_VERSION`
- Extending [VkFormatFeatureFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html):

  - [VK\_FORMAT\_FEATURE\_SAMPLED\_IMAGE\_FILTER\_MINMAX\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)
- Extending [VkSamplerReductionMode](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerReductionMode.html):

  - [VK\_SAMPLER\_REDUCTION\_MODE\_MAX\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerReductionModeEXT.html)
  - [VK\_SAMPLER\_REDUCTION\_MODE\_MIN\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerReductionModeEXT.html)
  - [VK\_SAMPLER\_REDUCTION\_MODE\_WEIGHTED\_AVERAGE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerReductionModeEXT.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SAMPLER\_FILTER\_MINMAX\_PROPERTIES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SAMPLER\_REDUCTION\_MODE\_CREATE\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
