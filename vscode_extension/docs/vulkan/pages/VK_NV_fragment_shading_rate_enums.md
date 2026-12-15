[**VK_NV_fragment_shading_rate_enums**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_fragment_shading_rate_enums.html) — device extension

## Description

This extension builds on the fragment shading rate functionality provided by the VK\_KHR\_fragment\_shading\_rate extension, adding support for “supersample” fragment shading rates that trigger multiple fragment shader invocations per pixel as well as a “no invocations” shading rate that discards any portions of a primitive that would use that shading rate.

## New Commands

- [vkCmdSetFragmentShadingRateEnumNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetFragmentShadingRateEnumNV.html)

## New Structures

- Extending [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html):

  - [VkPipelineFragmentShadingRateEnumStateCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineFragmentShadingRateEnumStateCreateInfoNV.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceFragmentShadingRateEnumsFeaturesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFragmentShadingRateEnumsFeaturesNV.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceFragmentShadingRateEnumsPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFragmentShadingRateEnumsPropertiesNV.html)

## New Enums

- [VkFragmentShadingRateNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkFragmentShadingRateNV.html)
- [VkFragmentShadingRateTypeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkFragmentShadingRateTypeNV.html)

## New Enum Constants

- `VK_NV_FRAGMENT_SHADING_RATE_ENUMS_EXTENSION_NAME`
- `VK_NV_FRAGMENT_SHADING_RATE_ENUMS_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_FRAGMENT\_SHADING\_RATE\_ENUMS\_FEATURES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_FRAGMENT\_SHADING\_RATE\_ENUMS\_PROPERTIES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PIPELINE\_FRAGMENT\_SHADING\_RATE\_ENUM\_STATE\_CREATE\_INFO\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
